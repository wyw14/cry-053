# Bug reproduction

Submit malformed JSON with the syntax error on a later line. The parser rejects it but reports a line number one less than the actual error location.
