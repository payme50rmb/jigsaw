package helpers

type FuncCloser func()

func (f FuncCloser) Close() {
	f()
}
