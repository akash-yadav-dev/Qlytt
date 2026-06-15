# Failure test matrix

The integration suite covers stale completion fencing, lease-expiry retry, and
retry exhaustion. Public beta additionally requires process-level tests that
terminate workers and the server before assignment, after claim, during handler
execution, and after handler side effects but before acknowledgement.
