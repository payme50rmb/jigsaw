package contract

type Module interface {
}

type ModuleName string

type Nameable interface {
	Name() ModuleName
}

type Sortable interface {
	Sort() int
}
