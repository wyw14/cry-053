# Bug reproduction

Validate a valid package, remove one required value from the in-memory package while keeping its id, then call import. The stale valid report is accepted and the changed package is persisted.
