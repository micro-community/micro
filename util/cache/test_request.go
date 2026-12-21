package cache

type testRequest struct {
	service  string
	method   string
	endpoint string
	body     interface{}
}

func (r *testRequest) Service() string   { return r.service }
func (r *testRequest) Method() string    { return r.method }
func (r *testRequest) Endpoint() string  { return r.endpoint }
func (r *testRequest) Body() interface{} { return r.body }
