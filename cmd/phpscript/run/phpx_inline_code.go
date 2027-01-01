package run

// inlineCodeArgv returns php -r's $argv, dropping one -- separator the caller wrote.
func inlineCodeArgv(args []string) []string {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	return append([]string{stdinName}, args...)
}

// inlineCodeSource names php -r diagnostics "Command line code" and tags the source.
func inlineCodeSource(name, source string) (string, string) {
	return "Command line code", "<?php " + source
}
