//go:build phpx

package modelutil

func init() {
	byRefArgs["getopt"] = map[int]bool{2: true}
}
