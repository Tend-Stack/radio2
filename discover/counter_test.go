package discover

import "sync/atomic"

type int32Counter struct{ n atomic.Int32 }

func (c *int32Counter) inc()       { c.n.Add(1) }
func (c *int32Counter) get() int32 { return c.n.Load() }
