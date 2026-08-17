package mmapwin
type Window struct { data []byte }
func New(data []byte) *Window { return &Window{data: data} }
func (w *Window) Slice(off, n int) []byte { return w.data[off : off+n] }
