package ioerr
import ("errors"; "fmt")
var ErrBase = errors.New("io: base")
func Wrap(err error) error { return fmt.Errorf("wrap: %v", err) }
