# Bug reproduction

Register a configuration type with a required field, then submit a package whose value for that field is only whitespace. The validation response reports the package as valid. A non-blank value follows the normal path.
