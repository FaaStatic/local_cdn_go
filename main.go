package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	Fiberlog "github.com/gofiber/fiber/v2/log"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/keyauth"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)



func main(){
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	keyAuth := os.Getenv("KEY_AUTH")

	app := fiber.New(fiber.Config{
		Prefork: true,
		ServerHeader: "CDN COIP Local",
		StrictRouting:true,
		BodyLimit: 100*1024*1024,
	})

	app.Use(logger.New(logger.Config{
        Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
        TimeFormat: "15:04:05",
        TimeZone:   "Local",
    }))

	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			Fiberlog.Info("Origin: " + origin)
			return true
		},
        AllowMethods: "GET,HEAD,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
        AllowCredentials: true,
    }))


	app.Use(keyauth.New(keyauth.Config{

	   KeyLookup: "header:Authorization",
       Next: func(c *fiber.Ctx) bool {
            return c.Method() == "OPTIONS"
        },
     Validator: func(c *fiber.Ctx, key string) (bool, error) {
            
            if key == keyAuth {
                return true, nil
            }
            
         
            expectedBearer := "Bearer " + keyAuth
            if key == expectedBearer {
                return true, nil
            }

            return false, nil
        },
    }))

	app.Static("/coip-mobile", "./coip-mobile", fiber.Static{
		Compress:      true,
        ByteRange:     true, 
        Browse:        false,
        MaxAge:        3600 * 24 * 365, 
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("CDN COIP Local")
	})

	app.Get("/coip-mobile/*", func(c *fiber.Ctx) error {
		filename:= c.Params("*")
		localPath := filepath.Join("./coip-mobile", filename)
		Fiberlog.Info("Requesting file: " + filename)
		if strings.HasSuffix(filename, ".bundle") || strings.HasSuffix(filename, ".js") {
			c.Set("Content-Type", "application/javascript")
		} else if strings.HasSuffix(filename, ".json") {
			c.Set("Content-Type", "application/json")
		}
		return c.SendFile(localPath)
	})

	app.Get("/manifest", func(c *fiber.Ctx) error {
		c.Set("Cache-Control", "public, max-age=0, must-revalidate")
        c.Type("json")
		return c.SendFile("./coip/manifest.json")
	})

	app.Use(func(c *fiber.Ctx) error {
        return c.SendStatus(404)
    })
   Fiberlog.SetLevel(Fiberlog.LevelDebug)
   log.Fatal(app.Listen(":3000"))
}