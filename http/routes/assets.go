package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"
)

var assetsHandler = (&fasthttp.FS{
	Root:               "./assets",
	PathRewrite:        fasthttp.NewPathSlashesStripper(1),
	KeepHeadersOnError: true,
	PathNotFound: func(ctx *fasthttp.RequestCtx) {
		ctx.SetStatusCode(fiber.StatusNotFound)
	},
}).NewRequestHandler()

func ServeAssets(c fiber.Ctx) error {
	assetsHandler(c.RequestCtx())

	if c.Response().StatusCode() == fiber.StatusNotFound || c.Response().StatusCode() == fiber.StatusForbidden {
		c.RequestCtx().SetContentType("")
		c.Response().SetStatusCode(fiber.StatusOK)
		c.Response().SetBodyString("")
		return c.Next()
	}
	return nil
}
