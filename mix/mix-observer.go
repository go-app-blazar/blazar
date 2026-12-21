package mix

type MixObserver struct {
	IObserve []any
}

func (c *MixObserver) MixObserve(values ...any) {
	c.IObserve = append(c.IObserve, values...)
}
