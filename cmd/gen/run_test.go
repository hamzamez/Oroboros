package gen

// run is Run with its options in order, for a test; the three a few tests set are the process's.
func run(targetDir, src, target, out, name, path string, checked bool, bigRepr string) error {
	return compile(Options{Targets: targetDir, Src: src, Target: target, Out: out, Name: name, Path: path, Checked: checked, BigRepr: bigRepr,
		IR: irOut, Package: goPackage, PackageSaid: packageSet}, func() {})
}

var (
	irOut      string
	goPackage  = "gauntlet"
	packageSet bool
)
