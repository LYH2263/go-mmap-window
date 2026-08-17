package mmapwin
type Window struct { data []byte }
func New(data []byte) *Window { return &Window{data: append([]byte(nil), data...)} }
func (w *Window) Slice(off, n int) []byte {
	seg := w.data[off : off+n]
	out := make([]byte, n)
	copy(out, seg)
	return out
}
