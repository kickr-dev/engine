/*
Package parser provides a bunch of functions to be wrapped with engine.Parser function signature.

# Example

	type Config struct { ... }

	func CustomParser(ctx context.Context, destdir string, config *Config) error {
		...
	}

	var _ engine.Parser[Config] = CustomParser // ensure interface is implemented

	// single parser call
	func main() {
		var config Config
		err := CustomParser(ctx, "path/to/dir", &config)
		// handle err
	}

	// fully used with engine.Generate
	func main() {
		destdir, _ := os.Getwd()

		var config Config
		err := engine.Generate(ctx, destdir, config, []engine.Parser[Config]{CustomParser}, ...)
		// handle err
	}
*/
package parser
