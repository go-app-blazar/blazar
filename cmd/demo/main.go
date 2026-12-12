package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/blazarapp"
	"github.com/go-app-blazar/blazar/demo"
	"github.com/go-app-blazar/blazar/matchmedia"
	"github.com/go-app-blazar/blazar/plugin/fontawesome"
	"github.com/go-app-blazar/blazar/plugin/heroicons"
	"github.com/go-app-blazar/blazar/plugin/lucide"
	"github.com/go-app-blazar/router"
	"github.com/joho/godotenv"
	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// The main function is the entry point where the app is configured and started.
// It is executed in 2 different environments: A client (the web browser) and a
// server.
func main() {
	ctx := context.Background()

	godotenv.Load(".env")

	{
		logLevel := "info"
		if value := app.Getenv("LOG_LEVEL"); value != "" {
			logLevel = value
		}
		slogConfig := slog.HandlerOptions{
			Level:     slog.LevelInfo,
			AddSource: true,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if a.Key == slog.SourceKey {
					source, _ := a.Value.Any().(*slog.Source)
					if source != nil {
						source.File = filepath.Base(source.File)
					}
				}
				return a
			},
		}
		switch strings.ToLower(logLevel) {
		case "debug":
			slogConfig.Level = slog.LevelDebug
		case "info":
			slogConfig.Level = slog.LevelInfo
		case "warn":
			slogConfig.Level = slog.LevelWarn
		case "error":
			slogConfig.Level = slog.LevelError
		}
		var handler slog.Handler
		if app.IsServer {
			//handler = slog.NewTextHandler(os.Stderr, &slogConfig)
			w := os.Stderr
			handler =
				tint.NewHandler(w, &tint.Options{
					NoColor:     !isatty.IsTerminal(w.Fd()),
					AddSource:   slogConfig.AddSource,
					Level:       slogConfig.Level,
					ReplaceAttr: slogConfig.ReplaceAttr,
				})
		} else {
			handler = &JavascriptConsoleLogger{
				Level: slogConfig.Level,
			}
		}
		slog.SetDefault(slog.New(slog.NewMultiHandler(
			handler,
		)))
	}

	matchmedia.Debug(true)
	blazar.DebugMainLayout(true)
	router.Debug(true)

	router.Register(ctx,
		router.Route{
			Path: "/",
			Component: func() app.Composer {
				return blazar.MainLayoutComposer().
					HeadlineBodyFunction(func() []app.UI {
						return []app.UI{
							app.A().
								Href("/").
								Text("Blazar Demo"),
						}
					}).
					DrawerBodyFunction(func() []app.UI {
						return []app.UI{
							app.Div().
								Body(
									blazar.Item().
										Label("App Bar").
										To("/app-bar"),
									blazar.Item().
										Label("Button").
										To("/button"),
									blazar.Item().
										Label("Card").
										To("/card"),
									blazar.Item().
										Label("Collapse").
										To("/collapse"),
									blazar.Item().
										Label("Copy").
										To("/copy"),
									blazar.Item().
										Label("Form").
										To("/form"),
									blazar.Item().
										Label("Icon").
										To("/icon"),
									blazar.Item().
										Label("Input").
										To("/input"),
									blazar.Item().
										Label("Media").
										To("/media"),
									blazar.Item().
										Label("Progress").
										To("/progress"),
									blazar.Item().
										Label("Select").
										To("/select"),
									blazar.Item().
										Label("Snackbar").
										To("/snackbar"),
									blazar.Item().
										Label("StatusBar").
										To("/statusbar"),
									blazar.Item().
										Label("Table").
										To("/table"),
								),
						}
					})
			},
			Children: []router.Route{
				{
					Path: "/",
					Component: func() app.Composer {
						return &demo.IndexPage{}
					},
				},
				{
					Path: "/app-bar",
					Component: func() app.Composer {
						return &demo.AppBarPage{}
					},
				},
				{
					Path: "/button",
					Component: func() app.Composer {
						return &demo.ButtonPage{}
					},
				},
				{
					Path: "/card",
					Component: func() app.Composer {
						return &demo.CardPage{}
					},
				},
				{
					Path: "/collapse",
					Component: func() app.Composer {
						return &demo.CollapsePage{}
					},
				},
				{
					Path: "/copy",
					Component: func() app.Composer {
						return &demo.CopyPage{}
					},
				},
				{
					Path: "/form",
					Component: func() app.Composer {
						return &demo.FormPage{}
					},
				},
				{
					Path: "/icon",
					Component: func() app.Composer {
						return &demo.IconPage{}
					},
				},
				{
					Path: "/input",
					Component: func() app.Composer {
						return &demo.InputPage{}
					},
				},
				{
					Path: "/media",
					Component: func() app.Composer {
						return &demo.MediaPage{}
					},
				},
				{
					Path: "/progress",
					Component: func() app.Composer {
						return &demo.ProgressPage{}
					},
				},
				{
					Path: "/select",
					Component: func() app.Composer {
						return &demo.SelectPage{}
					},
				},
				{
					Path: "/snackbar",
					Component: func() app.Composer {
						return &demo.SnackbarPage{}
					},
				},
				{
					Path: "/statusbar",
					Component: func() app.Composer {
						return &demo.StatusBarPage{}
					},
				},
				{
					Path: "/table",
					Component: func() app.Composer {
						return &demo.TablePage{}
					},
				},
			},
		},
	)

	disableServiceWorker := false
	if value := os.Getenv("DISABLE_SERVICE_WORKER"); value != "" {
		v, err := strconv.ParseBool(value)
		if err != nil {
			slog.ErrorContext(ctx, "Could not parse DISABLE_SERVICE_WORKER", "err", err)
		} else {
			disableServiceWorker = v
		}
	}

	generateStaticFiles := false
	if value := os.Getenv("GENERATE_STATIC_FILES"); value != "" {
		v, err := strconv.ParseBool(value)
		if err != nil {
			slog.ErrorContext(ctx, "Could not parse GENERATE_STATIC_FILES", "err", err)
		} else {
			generateStaticFiles = v
		}
	}

	blazarApp := blazarapp.NewApp(blazarapp.Config{
		Name:        "UI Demo",
		Description: "UI Demo",
		Title:       "UI Demo",
		Env: map[string]string{
			"LOG_LEVEL": os.Getenv("LOG_LEVEL"),
		},
	})
	blazarApp.AddPlugin(blazarapp.DefaultPlugins()...)
	blazarApp.AddPlugin(fontawesome.NewPlugin(fontawesome.Config{
		Location: "/web/fontawesome/",
		Minify:   false,
	}))
	blazarApp.AddPlugin(heroicons.NewPlugin(heroicons.Config{
		Location: "/web/heroicons/",
	}))
	/*
		blazarApp.AddPlugin(tabler.NewPlugin(tabler.Config{
			Location: "/web/tabler/",
		}))
	*/
	blazarApp.AddPlugin(lucide.NewPlugin(lucide.Config{
		Location: "/web/lucide/",
	}))

	slog.InfoContext(ctx, "Disable service worker?", "disableServiceWorker", disableServiceWorker)
	if disableServiceWorker {
		blazarApp.DisableServiceWorker(disableServiceWorker)
	}
	blazarApp.AutoDisableServiceWorker(true)

	// Run the app when on browser; otherwise, move on.
	blazarApp.RunWhenOnBrowser()

	wrapper := http.NewServeMux()
	wrapper.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		slog.InfoContext(r.Context(), "[in] Request", "method", r.Method, "url", r.URL.String())
		wrappedResponseWriter := &ResponseWriter{
			writer: w,
		}
		wrappedResponseWriter.Info.StatusCode = http.StatusOK
		blazarApp.ServeHTTP(wrappedResponseWriter, r)
		slog.InfoContext(r.Context(), "[out] Request", "method", r.Method, "url", r.URL.String(), "code", wrappedResponseWriter.Info.StatusCode)
	})

	if generateStaticFiles {
		err := blazarApp.GenerateStaticFiles()
		if err != nil {
			slog.ErrorContext(ctx, "Could not generate static files", "err", err)
			os.Exit(1)
		}
		slog.InfoContext(ctx, "Static files generated successfully.")
		os.Exit(0)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8001"
	}
	if err := http.ListenAndServe(":"+port, wrapper); err != nil {
		slog.ErrorContext(ctx, "Could not start server", "err", err)
		os.Exit(1)
	}
}

type ResponseWriter struct {
	writer http.ResponseWriter

	Info struct {
		StatusCode   int
		BytesWritten uint64
	}
}

var _ http.ResponseWriter = (*ResponseWriter)(nil)

func (w *ResponseWriter) Header() http.Header {
	return w.writer.Header()
}

func (w *ResponseWriter) Write(contents []byte) (int, error) {
	count, err := w.writer.Write(contents)
	if err != nil {
		return count, err
	}
	w.Info.BytesWritten += uint64(count)
	return count, err
}

func (w *ResponseWriter) WriteHeader(statusCode int) {
	w.Info.StatusCode = statusCode
	w.writer.WriteHeader(statusCode)
}

type JavascriptConsoleLogger struct {
	Level slog.Leveler
	attrs []slog.Attr
	group string
}

var _ slog.Handler = (*JavascriptConsoleLogger)(nil)

func (h *JavascriptConsoleLogger) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.Level.Level()
}
func (h *JavascriptConsoleLogger) Handle(ctx context.Context, record slog.Record) error {
	if app.IsServer {
		return nil
	}
	var variables []any
	variables = append(variables, record.Message)
	record.Attrs(func(a slog.Attr) bool {
		variables = append(variables, a.Key, "=", a.Value)
		return true
	})
	switch record.Level {
	case slog.LevelDebug:
		app.Log(variables...) // TODO: Can we do console.debug?
	case slog.LevelInfo:
		app.Log(variables...)
	case slog.LevelWarn:
		app.Log(variables...) // TODO: Can we do console.warn?
	case slog.LevelError:
		app.Log(variables...) // TODO: Can we do console.error?
	default:
		app.Log(variables...)
	}
	return nil
}
func (h *JavascriptConsoleLogger) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandler := JavascriptConsoleLogger{
		group: h.group,
	}
	newHandler.attrs = append(newHandler.attrs, h.attrs...)
	newHandler.attrs = append(newHandler.attrs, attrs...)

	return &newHandler
}
func (h *JavascriptConsoleLogger) WithGroup(name string) slog.Handler {
	newHandler := JavascriptConsoleLogger{
		group: name,
	}
	newHandler.attrs = append(newHandler.attrs, h.attrs...)

	return &newHandler
}
