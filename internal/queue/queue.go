package queue

import "sync"

type Queue struct {
	building bool
	lock     sync.Mutex
}

func (q *Queue) Start() bool {

	q.lock.Lock()
	defer q.lock.Unlock()

	if q.building {
		return false
	}

	q.building = true
	return true
}

func (q *Queue) Done() {

	q.lock.Lock()
	defer q.lock.Unlock()

	q.building = false
}