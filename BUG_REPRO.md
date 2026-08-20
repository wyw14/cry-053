# Bug reproduction

The impact index omits a consumer when the source has a single reference. The target test builds a package with that reference and checks the reverse-dependency result.
