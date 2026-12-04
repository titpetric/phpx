//go:build phpx

package phpx

import (
	"context"
	"strings"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\Getopt`, registerGetopt)
}

const (
	getoptNone = iota
	getoptRequired
	getoptOptional
)

func registerGetopt(rt *runner.Runtime) {
	rt.RegisterFunc("getopt", getopt)
}

// getopt parses the command line phpunit's launcher reads, answering php's
// array of option names to values and writing the index of the first argument
// it left unparsed.
func getopt(ctx context.Context, short string, long any, rest func(any)) any {
	request, _ := runner.RequestContext(ctx)
	out := model.NewArray()
	shortSpecs := getoptShortSpecs(short)
	longSpecs := make(map[string]int)
	modelutil.RangeValues(long, func(_, spec any) bool {
		name, kind := getoptLongSpec(spec)
		if name != "" {
			longSpecs[name] = kind
		}
		return true
	})
	args := request.Argv
	stop := len(args)
parse:
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			stop = i + 1
			break
		}
		if len(arg) < 2 || arg[0] != '-' {
			stop = i
			break
		}
		if strings.HasPrefix(arg, "--") {
			name, value, hasValue := strings.Cut(arg[2:], "=")
			kind, known := longSpecs[name]
			if !known {
				continue
			}
			if hasValue && value == "" {
				continue
			}
			var item any = value
			switch kind {
			case getoptRequired:
				if !hasValue {
					if i+1 >= len(args) {
						break parse
					}
					i++
					item = args[i]
				}
				getoptAdd(out, name, item)
			case getoptOptional:
				if !hasValue {
					item = false
				}
				getoptAdd(out, name, item)
			default:
				getoptAdd(out, name, false)
			}
			continue
		}
		body := arg[1:]
		for j := 0; j < len(body); j++ {
			kind, known := shortSpecs[body[j]]
			if !known {
				continue
			}
			name := string(body[j])
			switch kind {
			case getoptRequired:
				if j+1 < len(body) {
					getoptAdd(out, name, strings.TrimPrefix(body[j+1:], "="))
					j = len(body)
					continue
				}
				if i+1 >= len(args) {
					break parse
				}
				i++
				getoptAdd(out, name, args[i])
			case getoptOptional:
				if j+1 < len(body) {
					getoptAdd(out, name, strings.TrimPrefix(body[j+1:], "="))
					j = len(body)
					continue
				}
				getoptAdd(out, name, false)
			default:
				getoptAdd(out, name, false)
			}
		}
	}
	if stop > len(args) {
		stop = len(args)
	}
	if rest != nil {
		rest(int64(stop))
	}
	return out
}

// getoptShortSpecs maps each short option to whether it takes a value.
func getoptShortSpecs(spec string) map[byte]int {
	out := make(map[byte]int, len(spec))
	for i := 0; i < len(spec); i++ {
		name := spec[i]
		kind := getoptNone
		if i+1 < len(spec) && spec[i+1] == ':' {
			kind = getoptRequired
			i++
			if i+1 < len(spec) && spec[i+1] == ':' {
				kind = getoptOptional
				i++
			}
		}
		out[name] = kind
	}
	return out
}

// getoptLongSpec splits one long option entry into its name and its kind.
func getoptLongSpec(spec any) (string, int) {
	name := phpval.String(spec)
	kind := getoptNone
	if strings.HasSuffix(name, "::") {
		kind = getoptOptional
		name = name[:len(name)-2]
	} else if strings.HasSuffix(name, ":") {
		kind = getoptRequired
		name = name[:len(name)-1]
	}
	return name, kind
}

// getoptAdd records an occurrence, php accumulating a repeated option into a
// list in the order it was given.
func getoptAdd(out *model.Array, name string, value any) {
	prev, ok := out.Get(name)
	if !ok {
		out.Set(name, value)
		return
	}
	list, ok := prev.(*model.Array)
	if !ok {
		list = model.NewArraySize(2)
		list.Append(prev)
		out.Set(name, list)
	}
	list.Append(value)
}
