package analysis

// SemanticsVersion is the version of the evaluation semantics
// implemented by BaseComputer. Workers include it in the tag keys under
// which they cache evaluation results, so that results computed by
// workers implementing different semantics are kept separate.
//
// This constant needs to be increased whenever a change causes
// evaluation of identical keys with identical dependency values to
// yield different results, such as changing the behavior of an existing
// Starlark builtin, changing how values are encoded, or changing which
// dependencies a function requests. Purely additive changes don't need
// it, as failed evaluations are not cached. Neither do changes to
// .bzl files of the embedded modules, as those are dependencies of the
// keys that use them.
const SemanticsVersion = 1
