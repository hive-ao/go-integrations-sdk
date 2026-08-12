// Package auth implements a Google OIDC relying party and stateless session
// cookie shared by every service that needs frefins.com Google Workspace
// login. It provides gin handlers/middleware for the login → callback → me →
// logout flow; consumers only need to supply Config and mount the routes.
package auth
