package config

// Target задаёт путь и маску, а также исключения
// Пример: "./dir/*.txt" или {path: "./dir/*", exclude: "*.tmp"}
type Target struct {
	Path    string `json:"path" yaml:"path"`
	Exclude string `json:"exclude" yaml:"exclude"`
}

// Dep описывает зависимость по имени и версии (semver range)
type Dep struct {
	Name string `json:"name" yaml:"name"`
	Ver  string `json:"ver" yaml:"ver"`
}

// PacketConfig — вход для create
// name+ver — имя и версия создаваемого архива
// targets — список масок/объектов Target
// packets — список зависимостей (опционально)
type PacketConfig struct {
	Name    string `json:"name" yaml:"name"`
	Ver     string `json:"ver" yaml:"ver"`
	Targets []any  `json:"targets" yaml:"targets"`
	Packets []Dep  `json:"packets" yaml:"packets"`
}

// PackagesConfig — вход для update
// packages — список необходимых пакетов/ограничений
// Например: {name:"packet-1", ver:">=1.0"}
type PackagesConfig struct {
	Packages []Dep `json:"packages" yaml:"packages"`
}
