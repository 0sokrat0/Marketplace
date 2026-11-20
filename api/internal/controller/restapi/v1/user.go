package v1

import (
	"net/http"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
)

func (r *V1) register(w http.ResponseWriter, req *http.Request) {
	body, ok := bind[request.Register](r, w, req, "restapi - v1 - register")
	if !ok {
		return
	}

	session, err := r.u.Register(req.Context(), body.Login, body.Password, body.RepeatPassword)
	if err != nil {
		r.fail(w, err, "restapi - v1 - register")

		return
	}

	r.respond(w, response.NewAuth(session))
}

func (r *V1) login(w http.ResponseWriter, req *http.Request) {
	body, ok := bind[request.Login](r, w, req, "restapi - v1 - login")
	if !ok {
		return
	}

	session, err := r.u.Login(req.Context(), body.Login, body.Password)
	if err != nil {
		r.fail(w, err, "restapi - v1 - login")

		return
	}

	r.respond(w, response.NewAuth(session))
}
