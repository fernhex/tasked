package auth

// builtinClient is tasked's own public OAuth client, so users can run
// `tasked login` without a Google Cloud account. It is not set up yet: it
// will live in a Google Cloud project dedicated to tasked once the checklist
// in docs/oauth-app.md is done (published and verified), not in anyone's
// personal project.
//
// The secret is committed on purpose: Google treats desktop-app client
// secrets as public, and PKCE protects the sign-in. Forks should register
// their own client rather than reuse this one.
//
// While these are empty, users must set TASKED_CLIENT_ID and
// TASKED_CLIENT_SECRET to their own client, and the release workflow refuses
// to publish a final (non-pre-release) version (TestBuiltinClientReleaseReady).
var builtinClient = Client{
	ID:     "",
	Secret: "",
	Source: "built-in",
}
