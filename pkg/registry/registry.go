package registry

type Service struct {
	Name      string
	Port      int
	EnvPrefix string
}

var Auth = Service{Name: "auth", Port: 6000, EnvPrefix: "AUTH"}
