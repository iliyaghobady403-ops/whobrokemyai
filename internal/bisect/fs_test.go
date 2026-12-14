package bisect

import "os"

func _mkdir(p string) error     { return os.MkdirAll(p, 0o755) }
func _write(p, c string) error  { return os.WriteFile(p, []byte(c), 0o644) }
func _exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
