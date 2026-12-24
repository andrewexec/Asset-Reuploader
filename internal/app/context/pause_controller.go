package context

import "sync"

type pauseController struct {
	paused bool
	mutex  sync.RWMutex
	signal chan struct{}
}

func newPauseController() *pauseController {
	signal := make(chan struct{})
	close(signal)

	return &pauseController{
		signal: signal,
	}
}

func (c *pauseController) WaitIfPaused() {
	c.mutex.RLock()
	signal := c.signal
	c.mutex.RUnlock()
	<-signal
}

func (c *pauseController) Pause() (success bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.paused {
		return false
	}

	c.signal = make(chan struct{})
	c.paused = true
	return true
}

func (c *pauseController) Unpause() (success bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if !c.paused {
		return false
	}

	close(c.signal)
	c.paused = false
	return true
}

func (c *pauseController) IsPaused() bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.paused
}
