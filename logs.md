- 

- test for race: `go run -race .`
- philosophy: multiple `*T` is fine, but if multiple goroutines touch shared state, synchronize them correctly.
- go will not provide ownership guarantees, your resp to synchronize access correctly

- in go, contructors are not part of the interface
- value receiver: `func (c Counter) get() int` -> `c = &self`
- pointer receiver `func (c *Counter) set()` -> `c = &mut self`

- a workspace stucture in go
```
mylib/                        ← module root
├── go.mod                    ← defines the module
├── math/                     ← package "math"
│   ├── arithmetic/           ← package "arithmetic"
│   │   ├── add.go
│   │   └── subtract.go
│   └── geometry/             ← package "geometry"
│       └── shapes.go
├── stringutils/              ← package "stringutils"
│   └── transform.go
└── examples/                 ← standalone binaries (have their own main)
    ├── math_example/
    │   └── main.go
    └── string_example/
        └── main.go
```