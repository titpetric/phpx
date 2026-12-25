package runner

import (
	"strconv"
	"time"
)

// PhpxSetCLIServer names the script a cli run executes, as php's cli SAPI
// names it: PHP_SELF, SCRIPT_NAME, SCRIPT_FILENAME and PATH_TRANSLATED carry
// the path the command line spelled, DOCUMENT_ROOT is empty, and the request
// time is this moment. The process environment joins $_SERVER under the same
// filter $_ENV uses, and the SAPI names overwrite any env of the same name. A
// framework reads PHP_SELF before its own bootstrap.
func (c *Context) PhpxSetCLIServer(script string) {
	if c.Server == nil {
		c.Server = map[string]string{}
	}
	for name, value := range ScriptEnvironment(nil) {
		c.Server[name] = value
	}
	for _, name := range []string{"PHP_SELF", "SCRIPT_NAME", "SCRIPT_FILENAME", "PATH_TRANSLATED"} {
		c.Server[name] = script
	}
	c.Server["DOCUMENT_ROOT"] = ""
	now := time.Now()
	c.Server["REQUEST_TIME"] = strconv.FormatInt(now.Unix(), 10)
	c.Server["REQUEST_TIME_FLOAT"] = strconv.FormatFloat(float64(now.UnixNano())/1e9, 'f', 4, 64)
}
