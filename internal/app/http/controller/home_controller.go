package controller

import (
	"myapp/internal/app/contracts"
)

// HomeController is the front page. It is also the template's example of a
// controller with dependencies and before/after actions: registered as
// new(HomeController), "Index", Going makes a new instance per request and
// calls Loader with what it asks for from the container.
type HomeController struct {
	ControllerBase

	logger contracts.Logger
}

// Loader gets the logger and registers the before/after actions. Every action
// that relies on a before-action must be in its Only(...).
func (c *HomeController) Loader(logger contracts.Logger) *HomeController {
	c.logger = logger

	c.AddBeforeAction(c.logVisit).Only("Index")
	c.AddAfterAction(c.logDone)

	return c
}

// logVisit runs before the action; returning false would stop the request.
func (c *HomeController) logVisit(request Request) bool {
	c.logger.Log("visit: " + request.R.URL.Path)
	return true
}

func (c *HomeController) logDone(request Request) {
	c.logger.Log("done: " + request.R.URL.Path)
}

// Index is the front page.
func (c *HomeController) Index() Result {
	return View("index", Params{"Title": "Going App", "Message": "Velkommen til Going"})
}
