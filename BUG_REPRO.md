# Bug reproduction

The export endpoint leaks a sensitive value instead of masking it. The target test uses a typed configuration package and checks that the downloaded JSON contains the mask while preserving ordinary fields.
