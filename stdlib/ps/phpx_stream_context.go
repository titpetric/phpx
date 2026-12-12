//go:build phpx

package ps

import (
	"fmt"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\Files\StreamContext`, registerPhpxStreamContext)
}

// streamContext is php's stream context resource: the options and params a
// stream opened with it reads. The wrapper functions here are not bound, so
// nothing consults it; the script round-trips it through the get/set surface
// and Dompdf builds one in every Options constructor. get_resource_type names
// it through PhpxResourceType.
type streamContext struct {
	options *model.Array
	params  *model.Array
}

// PhpxResource marks the context as php's resource for is_resource().
func (*streamContext) PhpxResource() {}

// PhpxResourceType names the handle as php's get_resource_type does.
func (*streamContext) PhpxResourceType() string { return "stream-context" }

// registerPhpxStreamContext installs php's stream context surface. Dompdf's
// Options constructor calls stream_context_create() for the default user agent
// before it renders anything, which is the wall akaunting's report PDF stopped
// on.
func registerPhpxStreamContext(rt *runner.Runtime) {
	defaultContext := newStreamContext(nil, nil)

	// stream_context_create returns a context holding copies of $options and
	// $params, so a write to the script's arrays after the call leaves it
	// unchanged, as php does.
	rt.RegisterFunc("stream_context_create", func(rest ...any) (any, error) {
		options, err := streamContextCopy("stream_context_create", rest, 0, "$options")
		if err != nil {
			return nil, err
		}
		params, err := streamContextCopy("stream_context_create", rest, 1, "$params")
		if err != nil {
			return nil, err
		}
		return &streamContext{options: options, params: params}, nil
	})
	// stream_context_get_default answers the one default context, writing the
	// options a script passes into it first.
	rt.RegisterFunc("stream_context_get_default", func(rest ...any) (any, error) {
		if len(rest) > 0 {
			options, err := streamContextCopy("stream_context_get_default", rest, 0, "$options")
			if err != nil {
				return nil, err
			}
			mergeStreamContext(defaultContext.options, options)
		}
		return defaultContext, nil
	})
	rt.RegisterFunc("stream_context_set_default", func(rest ...any) (any, error) {
		options, err := streamContextCopy("stream_context_set_default", rest, 0, "$options")
		if err != nil {
			return nil, err
		}
		mergeStreamContext(defaultContext.options, options)
		return defaultContext, nil
	})
	// stream_context_get_options answers a copy of the context's options.
	rt.RegisterFunc("stream_context_get_options", func(value any) (any, error) {
		ctx, err := streamContextArg("stream_context_get_options", value)
		if err != nil {
			return nil, err
		}
		return copyStreamArray(ctx.options), nil
	})
	// stream_context_set_option takes the four-argument form (wrapper, option,
	// value) or the two-argument form over an options array, and answers
	// whether the write happened.
	rt.RegisterFunc("stream_context_set_option", func(value any, wrapper any, rest ...any) (any, error) {
		ctx, err := streamContextArg("stream_context_set_option", value)
		if err != nil {
			return nil, err
		}
		if modelutil.IsCollection(wrapper) {
			options, err := streamContextArray(wrapper)
			if err != nil {
				return nil, err
			}
			mergeStreamContext(ctx.options, options)
			return true, nil
		}
		name, ok := wrapper.(string)
		if !ok {
			return nil, streamTypeError("stream_context_set_option(): Argument #2 ($wrapper_or_options) must be of type array|string, " + phpType(wrapper) + " given")
		}
		if len(rest) < 2 {
			return nil, streamValueError("stream_context_set_option(): Argument #3 ($option_name) cannot be null when argument #2 ($wrapper_or_options) is a string")
		}
		option, ok := rest[0].(string)
		if !ok {
			return nil, streamTypeError("stream_context_set_option(): Argument #3 ($option_name) must be of type string, " + phpType(rest[0]) + " given")
		}
		heldValue, _ := ctx.options.Get(name)
		held, ok := heldValue.(*model.Array)
		if !ok {
			held = model.NewArray()
			ctx.options.Set(name, held)
		}
		held.Set(option, rest[1])
		return true, nil
	})
	// stream_context_get_params answers php's two keys: the notification
	// callback a script set, and the options.
	rt.RegisterFunc("stream_context_get_params", func(value any) (any, error) {
		ctx, err := streamContextArg("stream_context_get_params", value)
		if err != nil {
			return nil, err
		}
		out := model.NewArray()
		notification, ok := ctx.params.Get("notification")
		if !ok {
			notification = nil
		}
		out.Set("notification", notification)
		out.Set("options", copyStreamArray(ctx.options))
		return out, nil
	})
	rt.RegisterFunc("stream_context_set_params", func(value any, params any) (any, error) {
		ctx, err := streamContextArg("stream_context_set_params", value)
		if err != nil {
			return nil, err
		}
		set, err := streamContextArray(params)
		if err != nil {
			return nil, err
		}
		mergeStreamOptions(ctx.params, set)
		return true, nil
	})
}

// newStreamContext returns a context holding empty options and params.
func newStreamContext(options, params *model.Array) *streamContext {
	if options == nil {
		options = model.NewArray()
	}
	if params == nil {
		params = model.NewArray()
	}
	return &streamContext{options: options, params: params}
}

// streamTypeError is the TypeError php raises for an argument of the wrong type.
type streamTypeError string

func (e streamTypeError) Error() string { return string(e) }

func (e streamTypeError) ThrowableClass() string { return "TypeError" }

// streamValueError is the ValueError php raises for a missing option name.
type streamValueError string

func (e streamValueError) Error() string { return string(e) }

func (e streamValueError) ThrowableClass() string { return "ValueError" }

// streamContextArg checks the resource a context function takes.
func streamContextArg(name string, value any) (*streamContext, error) {
	ctx, ok := value.(*streamContext)
	if !ok || ctx == nil {
		return nil, streamTypeError(name + "(): Argument #1 ($stream_or_context) must be of type resource, " + phpType(value) + " given")
	}
	return ctx, nil
}

// streamContextCopy reads the optional argument at index from the variadic
// binding arguments. An argument the script left out is an empty array.
func streamContextCopy(name string, args []any, index int, label string) (*model.Array, error) {
	if index >= len(args) {
		return model.NewArray(), nil
	}
	out, err := streamContextArray(args[index])
	if err != nil {
		return nil, streamTypeError(fmt.Sprintf("%s(): Argument #%d (%s) must be of type ?array, %s given", name, index+1, label, phpType(args[index])))
	}
	return out, nil
}

// streamContextArray copies an options array so the context never shares
// storage with the script's value. A nested array is copied too, which is what
// php's own copy does.
func streamContextArray(value any) (*model.Array, error) {
	switch x := value.(type) {
	case nil:
		return model.NewArray(), nil
	case *model.Array:
		if x == nil {
			return model.NewArray(), nil
		}
		out := model.NewArray()
		x.Range(func(k, v any) bool {
			out.Set(k, copyStreamValue(v))
			return true
		})
		return out, nil
	}
	if !modelutil.IsCollection(value) {
		return nil, streamTypeError("must be of type ?array, " + phpType(value) + " given")
	}
	out := model.NewArray()
	modelutil.RangeValues(value, func(k, v any) bool {
		out.Set(k, copyStreamValue(v))
		return true
	})
	return out, nil
}

// copyStreamValue copies a nested array so a write to the script's array leaves
// the context unchanged.
func copyStreamValue(v any) any {
	if a, ok := v.(*model.Array); ok {
		copied, err := streamContextArray(a)
		if err == nil {
			return copied
		}
	}
	return v
}

// copyStreamArray copies an array, a nil array answering an empty one.
func copyStreamArray(a *model.Array) *model.Array {
	copied, err := streamContextArray(a)
	if err != nil {
		return model.NewArray()
	}
	return copied
}

// mergeStreamContext writes every wrapper's options from src into dst.
func mergeStreamContext(dst, src *model.Array) {
	src.Range(func(wrapper, opts any) bool {
		name, ok := wrapper.(string)
		if !ok {
			return true
		}
		heldValue, _ := dst.Get(name)
		held, ok := heldValue.(*model.Array)
		if !ok {
			held = model.NewArray()
			dst.Set(name, held)
		}
		mergeStreamOptions(held, opts)
		return true
	})
}

// mergeStreamOptions writes each option of src into dst.
func mergeStreamOptions(dst *model.Array, src any) {
	modelutil.RangeValues(src, func(option, value any) bool {
		dst.Set(option, value)
		return true
	})
}
