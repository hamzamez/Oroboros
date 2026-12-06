package core

import ()

// noLibraries is a resolver that finds no file, so every `use` is unresolved —
// which is how a target-provided module looks.
func noLibraries(string) ([]Form, bool, error) { return nil, false, nil }

// snippetResolver finds a test's library modules in a map of sources, written
// in the notation the test's snippets are (reduce.go, Resolver).
func snippetResolver(files map[string]string) Resolver {
	return func(path string) ([]Form, bool, error) {
		src, ok := files[path]
		if !ok {
			return nil, false, nil
		}
		forms, err := ReadModule(src, path+".oro", path)
		return forms, true, err
	}
}
