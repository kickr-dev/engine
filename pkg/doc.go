/*
Package engine provides functions to create and generate a project layout.

It contains two main functions, Initialize and Generate, which split project initialization and project generation into two parts.

# Initialization

	type Config struct { ... }

	func main() {
		ctx := context.Background()

		config, err := engine.Initialize(ctx, engine.WithFormGroups(License))
		// handle err
	}

	func License(config *Config) *huh.Group {
		var license bool
		return huh.NewGroup(
			huh.NewConfirm().
				Title("Would you like to specify a license (optional)?").
				Value(&license),

			huh.NewSelect[string]().
				Title("Which one?").
				OptionsFunc(func() []huh.Option[string] {
					if !license {
						return nil
					}
					return huh.NewOptions(licenses...)
				}, &license).
				Validate(func(name string) error {
					if name != "" {
						config.License = &name
					}
					return nil
				}),
		)
	}

# Generation

	type Config struct {
		VCS parser.VCS
	}

	func main() {
		parent := context.Background()
		destdir, _ := os.Getwd()

		// run generation
		engine.SetLogger(logger)
		ctx := engine.ContextWithOptions(parent, engine.Options{Force: false})
		err := engine.Generate(ctx, destdir, config,
			[]engine.Parser[Config]{ParserGit},
			[]engine.Generator[Config]{engine.GeneratorTemplates(os.DirFS("path/to/templates"), Templates())})
		// handle err
	}

	func ParserGit(ctx context.Context, destdir string, config *Config) error {
		vcs, err := parser.Git(destdir)
		if err != nil {
			engine.GetLogger().Warnf("failed to retrieve git vcs configuration: %v", err)
			return nil // a repository may not be a git repository
		}
		engine.GetLogger().Infof("git repository detected")

		config.VCS = vcs
		return nil
	}

	func Templates() []engine.Template[Config] {
		name := ".gitignore"
		return []engine.Template[Config]{
			{
				Delimiters: engine.DelimitersBracket(),
				// EmptyPolicy can be given to tune empty generated files removal, see the appropriate documentation
				EmptyPolicy: engine.PolicyKeepEmpty,
				// GeneratePolicy can be given to tune generation (always generate, remove or skip the file),
				// see the appropriate documentation and StaticPolicy, RemoveIf or SkipIfExists helpers
				GeneratePolicy: engine.StaticPolicy[Config](engine.PolicyAlways),
				Globs:          engine.GlobsWithPart(name),
				Out:            name,
				// Patches applies further transformations to the generated file after it's written
				Patches: []string{"path/to/file.patch"},
				// Sections regenerates only delimited parts of an existing file instead of skipping it
				Sections: []engine.Section{{Begin: "# BEGIN_SECTION", End: "# END_SECTION"}},
			},
		}
	}
*/
package engine
