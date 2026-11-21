package server

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path"

	"github.com/rabidaudio/inshrimpentation/database"
)

type AssetHost http.Handler

func StaticEmbeddedAssets(efs embed.FS, path string) (AssetHost, error) {
	assets, err := fs.Sub(efs, path)
	if err != nil {
		return nil, err
	}
	return http.FileServer(http.FS(assets)), nil
}

func DevServerAssets(ctx context.Context, upstream string) (AssetHost, error) {
	pr, err := database.ProjectRoot()
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "npm", "run", "dev")
	cmd.Dir = path.Join(pr, "frontend")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stdout
	if err = cmd.Start(); err != nil {
		return nil, fmt.Errorf("unable to start dev server: %w", err)
	}
	u, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}
	return httputil.NewSingleHostReverseProxy(u), nil
}
