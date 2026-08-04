package bootcamp

type Lock struct {
	lock bool
}

func (l *Lock) Lock() bool {
	if l.lock == false {
		l.lock = true
		return true
	}
	return false
}

func (l *Lock) Unlock() bool {
	if l.lock == true {
		l.lock = false
		return true

	}
	return false
}

func (l *Lock) IsLocked() bool {
	return l.lock
}

func NewLock() Lock {
	return Lock{
		lock: false,
	}
}
