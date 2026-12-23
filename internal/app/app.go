package app

const (
	Name    = "GoCode"
	Version = "0.1.0"
)

type Application struct {
	Name    string
	Version string
}

func New() Application {
	return Application{
		Name:    Name,
		Version: Version,
	}
}
