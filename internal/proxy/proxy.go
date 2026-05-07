package proxy

type Proxy struct {
	router *Router
}

func NewProxy(router *Router) *Proxy {
	return &Proxy{router: router}
}
