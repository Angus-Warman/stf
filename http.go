package stf

import (
	"context"
	"crypto/tls"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func HTTPJSON(w http.ResponseWriter, payload any) error {
	payloadBytes, err := json.Marshal(payload)

	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(payloadBytes)))
	w.WriteHeader(http.StatusOK)

	_, err = w.Write(payloadBytes)
	return err
}

func HTTPString(w http.ResponseWriter, payload string) error {
	payloadBytes := []byte(payload)

	w.Header().Set("Content-Type", "text/plain charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(payloadBytes)))
	w.WriteHeader(http.StatusOK)

	_, err := w.Write(payloadBytes)
	return err
}

func HTTPUserError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusBadRequest)
}

func HTTPServerError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func HTTPReadBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, err
	}

	return bodyBytes, nil
}

type HTTPOptions struct {
	HardShutdown        bool        // default false, graceful
	Port                int         // port to use if not set by env, default 8080
	PortEnvKey          string      // default "PORT"
	Host                string      // host to use if not set by env, default "127.0.0.1"
	HostEnvKey          string      // default "HOST"
	SkipLoggingRequests bool        // default false, all requests logged
	CertFile            string      // default empty
	KeyFile             string      // default empty
	Logger              *log.Logger // default use standard log
}

type httpSettings struct {
	GracefulShutdown bool
	Addr             string
	Host             string
	LogRequests      bool
	CertFile         string
	KeyFile          string
	Logger           *log.Logger
}

func getSettings(opts ...HTTPOptions) httpSettings {
	gracefulShutdown := true
	portNumber := 8080
	portEnvKey := "PORT"
	host := "127.0.0.1"
	hostEnvKey := "HOST"
	logRequests := true
	certFile := ""
	keyFile := ""
	logger := log.Default()

	var opt HTTPOptions

	if len(opts) > 0 {
		opt = opts[0]
	}

	if opt.HardShutdown {
		gracefulShutdown = false
	}

	if opt.Port > 0 {
		portNumber = opt.Port
	}

	if opt.PortEnvKey != "" {
		portEnvKey = opt.PortEnvKey
	}

	if opt.SkipLoggingRequests {
		logRequests = false
	}

	if opt.Logger != nil {
		logger = opt.Logger
	}

	if opt.Host != "" {
		host = opt.Host
	}

	if opt.CertFile != "" {
		certFile = opt.CertFile
	}

	if opt.KeyFile != "" {
		keyFile = opt.KeyFile
	}

	if portEnvKey != "" {
		envPort, ok := os.LookupEnv(portEnvKey)

		if ok {
			parsedEnvPort, err := strconv.ParseInt(envPort, 10, 64)

			if err == nil {
				portNumber = int(parsedEnvPort)
			}
		}
	}

	if hostEnvKey != "" {
		envHost, ok := os.LookupEnv(hostEnvKey)

		if ok {
			host = envHost
		}
	}

	addr := net.JoinHostPort(host, strconv.Itoa(portNumber))

	return httpSettings{
		GracefulShutdown: gracefulShutdown,
		LogRequests:      logRequests,
		Addr:             addr,
		Host:             host,
		CertFile:         certFile,
		KeyFile:          keyFile,
		Logger:           logger,
	}
}

func HTTPServe(mux *http.ServeMux, opts ...HTTPOptions) error {
	settings := getSettings(opts...)

	return httpServeWithSettings(mux, settings)
}

func httpServeWithSettings(mux *http.ServeMux, settings httpSettings) error {
	server, err := httpBuildServer(mux, settings)

	if err != nil {
		return err
	}

	httpPrintAddresses(server)

	if settings.GracefulShutdown {
		return httpServeWithIntercept(server)
	}

	return httpServeProtocol(server)
}

func httpLogRequestsMw(logger *log.Logger, next http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		logger.Printf("%v %v\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	}
	return http.HandlerFunc(fn)
}

func httpBuildServer(mux *http.ServeMux, settings httpSettings) (*http.Server, error) {
	var handler http.Handler = mux

	if settings.LogRequests {
		handler = httpLogRequestsMw(settings.Logger, handler)
	}

	server := &http.Server{
		Addr:     settings.Addr,
		Handler:  handler,
		ErrorLog: settings.Logger,
	}

	if settings.CertFile != "" && settings.KeyFile != "" {
		cert, err := tls.LoadX509KeyPair(settings.CertFile, settings.KeyFile)

		if err != nil {
			return nil, fmt.Errorf("TLS: %w", err)
		}

		server.TLSConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
		}
	}

	return server, nil
}

func httpServeWithIntercept(server *http.Server) error {
	baseCtx, cancelCtx := context.WithCancel(context.Background())
	defer cancelCtx()

	server.BaseContext = func(net.Listener) context.Context {
		return baseCtx
	}

	// Collect errors
	errChan := make(chan error, 1)

	// Intercept OS signals
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

	// Run the server
	go func() {
		err := httpServeProtocol(server)

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()

	// Block until server error or signal
	select {
	case err := <-errChan:
		return err
	case sig := <-signalChan:
		server.ErrorLog.Printf("signal %v, shutting down...\n", sig)
	}

	// Give in-flight requests time to complete
	timeout := 2 * time.Second
	shutdownCtx, shutdownFunc := context.WithTimeout(context.Background(), timeout)
	defer shutdownFunc()

	err := server.Shutdown(shutdownCtx)

	if err != nil {
		return err
	}

	server.ErrorLog.Println("goodbye")
	return nil
}

func httpServeProtocol(server *http.Server) error {
	if server.TLSConfig != nil {
		return server.ListenAndServeTLS("", "")
	} else {
		return server.ListenAndServe()
	}
}

func httpPrintAddresses(server *http.Server) {
	host, port, err := net.SplitHostPort(server.Addr)
	if err != nil {
		return
	}

	scheme := "http"
	if server.TLSConfig != nil {
		scheme = "https"
	}

	var urls []string
	for _, h := range httpDisplayHosts(host) {
		urls = append(urls, scheme+"://"+net.JoinHostPort(h, port))
	}

	if len(urls) == 1 {
		server.ErrorLog.Println("Listening on", urls[0])
		return
	}

	server.ErrorLog.Println("Listening on:\n  " + strings.Join(urls, "\n  "))
}

// httpDisplayHosts returns the httpDisplayHosts to display for a listen host. For wildcard
// addresses it returns every up, non-link-local IPv4 address on the machine.
func httpDisplayHosts(host string) []string {
	if ip := net.ParseIP(host); host != "" && (ip == nil || !ip.IsUnspecified()) {
		return []string{host}
	}

	var out []string
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP
			if ip.To4() == nil || ip.IsLinkLocalUnicast() || ip.IsMulticast() {
				continue
			}
			out = append(out, ip.String())
		}
	}

	if len(out) == 0 {
		return []string{"localhost"}
	}
	return out
}
