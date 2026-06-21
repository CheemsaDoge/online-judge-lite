package judge

import "fmt"

type Language struct {
	Name           string
	SourceFile     string
	CompileCommand string
	RunCommand     string
}

var languages = map[string]Language{
	"cpp17": {
		Name:           "cpp17",
		SourceFile:     "main.cpp",
		CompileCommand: "g++ -std=c++17 -O2 -pipe main.cpp -o main",
		RunCommand:     "chmod +x ./main && ./main < input.txt",
	},
}

func LanguageByName(name string) (Language, error) {
	language, ok := languages[name]
	if !ok {
		return Language{}, fmt.Errorf("unsupported language %q", name)
	}
	return language, nil
}
