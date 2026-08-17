package mmapwin_test
import ("testing"; "github.com/LYH2263/go-mmap-window/internal/mmapwin")
func TestSliceIndependent(t *testing.T) {
	orig := []byte("hello")
	w := mmapwin.New(orig)
	s := w.Slice(0, 5)
	orig[0] = 'H'
	if s[0] != 'h' { t.Fatalf("alias byte=%c", s[0]) }
}
