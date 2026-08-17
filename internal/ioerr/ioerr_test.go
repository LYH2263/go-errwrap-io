package ioerr_test
import ("errors"; "testing"; "github.com/LYH2263/go-errwrap-io/internal/ioerr")
func TestWrapUnwrap(t *testing.T) {
	e := ioerr.Wrap(ioerr.ErrBase)
	if !errors.Is(e, ioerr.ErrBase) { t.Fatal("Is failed") }
}
