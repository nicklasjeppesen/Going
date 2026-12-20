package controller

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/nicklasjeppesen/going_internal/super/channels"
	customrouter "github.com/nicklasjeppesen/going_internal/super/customrouter"
	"github.com/nicklasjeppesen/going_internal/super/response"
	"github.com/nicklasjeppesen/going_internal/super/view/template"

	usermodel "myapp/internal/app/models/user"
	viewProvider "myapp/internal/app/providers/view"

	_request "github.com/nicklasjeppesen/going_internal/super/request"
)

type Request = _request.Requestbase
type RequestBody[T any] = _request.RequestBodybase[T]

// View renders the template view ({{ define "area.page" }}) inside base.tmpl,
// with csrf_token, errors, old input and flash added.
var View = template.TemplateView{BaseView: "base", CustomViewFunctions: viewProvider.GetCustomViewFunction}.View

// Response is safe to share: With and WithErrors return a new Response for
// that one reply.
var Response = response.NewResponse()
var Fail = response.Fail{}

type Params = map[string]any

type Result = func(http.ResponseWriter, *http.Request)

// ControllerBase is what every controller embeds: Going's BaseController
// (AddBeforeAction / AddAfterAction, Route). It holds only shared HTTP
// plumbing, never business logic; a controller's dependencies come in its own
// Loader.
type ControllerBase struct {
	customrouter.BaseController
}

// websocketChannel sends a message to a websocket route from a controller:
// websocketChannel.SendMessageToSocket(channels.Socket{URL: "/ws/example", Message: "…"}).
var websocketChannel = channels.WebSocketMessageProvider{}

// NotFoundOr is 404 when err means "not found", otherwise 500.
func NotFoundOr(err error) Result {
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, usermodel.ErrNotFound) {
		return NotFound()
	}
	return ServerError(err)
}

// NotFound is 404.
func NotFound() Result {
	return Fail.StatusNotFound("Siden findes ikke")
}

// ServerError logs err and answers 500 without showing it.
func ServerError(err error) Result {
	log.Printf("error: %v", err)
	return Fail.StatusInternalServerError("Der skete en fejl")
}
