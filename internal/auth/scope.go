package auth

// ScopeAdmin lets a principal see where every repository's ingest stands and
// act on it (DESIGN-0031 §7). It is one literal, not an action of the scope
// grammar in pkg/doczcore/config: a .docz.yaml cannot name it, and docz-api
// never puts it in a token it issues. It opens no document.
//
// It is declared here, in the package the config, session, oauth, and authorize
// packages can all import; authorize.ScopeAdmin is the name to use elsewhere.
const ScopeAdmin = "docz:admin"
