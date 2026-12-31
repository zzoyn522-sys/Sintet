//go:build linux && cgo

package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
#include <string.h>
#include <stdio.h>
#include <stdlib.h>

// Read-only same-origin URI scheme: never contacts an HTTP server or reads arbitrary files.
typedef struct { GBytes *bytes; gchar *mime; } SintetAsset;
static GHashTable *sintet_assets=NULL;
static guint sintet_requests=0;
static void sintet_asset_free(gpointer ptr){SintetAsset*a=ptr;g_bytes_unref(a->bytes);g_free(a->mime);g_free(a);}
static void sintet_register_asset(const char *path,const char *mime,const void *data,size_t n){
 if(!sintet_assets)sintet_assets=g_hash_table_new_full(g_str_hash,g_str_equal,g_free,sintet_asset_free);
 SintetAsset*a=g_new0(SintetAsset,1);a->bytes=g_bytes_new(data,n);a->mime=g_strdup(mime);g_hash_table_replace(sintet_assets,g_strdup(path),a);
}
static void sintet_asset_request(WebKitURISchemeRequest *req,gpointer self){
 const gchar *full=webkit_uri_scheme_request_get_uri(req),*path=webkit_uri_scheme_request_get_path(req);
 const gchar *method=webkit_uri_scheme_request_get_http_method(req);
 SintetAsset*a=full && g_str_has_prefix(full,"sintet-preview://app/") && (!method||!strcmp(method,"GET")) && path?g_hash_table_lookup(sintet_assets,path):NULL;
 sintet_requests++;
 if(sintet_requests<=8)fprintf(stderr,"theme URI %u %s => %s\n",sintet_requests,path?path:"?",a?"ok":"missing");
 GBytes*bytes=a?g_bytes_ref(a->bytes):g_bytes_new_static("Not found",9);
 GInputStream*stream=g_memory_input_stream_new_from_bytes(bytes);
 WebKitURISchemeResponse*response=webkit_uri_scheme_response_new(stream,g_bytes_get_size(bytes));
 webkit_uri_scheme_response_set_status(response,a?200:404,a?"OK":"Not Found");
 webkit_uri_scheme_response_set_content_type(response,a?a->mime:"text/plain");
 SoupMessageHeaders*headers=soup_message_headers_new(SOUP_MESSAGE_HEADERS_RESPONSE);
 soup_message_headers_append(headers,"Cache-Control","no-store");
 soup_message_headers_append(headers,"Content-Security-Policy","default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; media-src 'self' blob:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'");
 webkit_uri_scheme_response_set_http_headers(response,headers);
 webkit_uri_scheme_request_finish_with_response(req,response);
 g_object_unref(response);g_object_unref(stream);g_bytes_unref(bytes);
}
static gboolean sintet_policy(WebKitWebView *view,WebKitPolicyDecision *decision,WebKitPolicyDecisionType type,gpointer state){
 if(type!=WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION && type!=WEBKIT_POLICY_DECISION_TYPE_NEW_WINDOW_ACTION)return FALSE;
 WebKitNavigationAction *a=webkit_navigation_policy_decision_get_navigation_action(WEBKIT_NAVIGATION_POLICY_DECISION(decision));
 const char *uri=webkit_uri_request_get_uri(webkit_navigation_action_get_request(a));
 if(type==WEBKIT_POLICY_DECISION_TYPE_NEW_WINDOW_ACTION || !uri || !g_str_has_prefix(uri,"sintet-preview://app/")){webkit_policy_decision_ignore(decision);return TRUE;}return FALSE;
}
// Isolated child renders only the app's synthetic theme preview page, not the desktop.
// WebKit requires a mapped surface for dependable frame scheduling on some GTK backends.
typedef struct { WebKitWebView *view; int n,w,h,fail,pending,loaded; char phase[512]; } SintetShot;
static const char *sintet_pages[]={"play","settings","profile"};
static void shot_fail(SintetShot*s,const char *reason){
 fprintf(stderr,"theme renderer: screen=%s phase=%s requests=%u: %s\n",sintet_pages[MIN(s->n,2)],s->phase,sintet_requests,reason);s->fail=1;gtk_main_quit();
}
static void shot_selected(GObject*source,GAsyncResult*result,gpointer state){
 SintetShot*s=state;GError*err=NULL;JSCValue*v=webkit_web_view_evaluate_javascript_finish(s->view,result,&err);
 if(v)g_object_unref(v);if(err){shot_fail(s,err->message);g_error_free(err);return;}s->pending=0;
}
static void shot_result(GObject*source,GAsyncResult*result,gpointer state){
 SintetShot*s=state;GError*e=NULL;cairo_surface_t*surface=webkit_web_view_get_snapshot_finish(s->view,result,&e);
 if(!surface||e){shot_fail(s,e?e->message:"empty snapshot");if(e)g_error_free(e);if(surface)cairo_surface_destroy(surface);return;}
 // Keep the genuine WebKit snapshot, but normalize to opaque RGB in-process.
 // Some GNOME Glycin builds cannot encode RGBA8 JPEG. Avoid that encoder completely.
 cairo_surface_t*rgb=cairo_image_surface_create(CAIRO_FORMAT_RGB24,s->w,s->h);
 cairo_t*cr=cairo_create(rgb);cairo_set_source_rgb(cr,0,0,0);cairo_paint(cr);
 cairo_set_source_surface(cr,surface,0,0);cairo_paint(cr);
 cairo_status_t status=cairo_status(cr);cairo_destroy(cr);cairo_surface_destroy(surface);
 if(status!=CAIRO_STATUS_SUCCESS || cairo_surface_status(rgb)!=CAIRO_STATUS_SUCCESS){cairo_surface_destroy(rgb);shot_fail(s,"opaque snapshot conversion failed");return;}
 cairo_surface_flush(rgb);unsigned char*data=cairo_image_surface_get_data(rgb);int stride=cairo_image_surface_get_stride(rgb);
 unsigned char*row=g_malloc(s->w*3);
 for(int y=0;y<s->h;y++){
  const guint32*src=(const guint32*)(data+y*stride);
  for(int x=0;x<s->w;x++){row[x*3]=(src[x]>>16)&255;row[x*3+1]=(src[x]>>8)&255;row[x*3+2]=src[x]&255;}
  if(fwrite(row,1,s->w*3,stdout)!=(size_t)(s->w*3)){g_free(row);cairo_surface_destroy(rgb);shot_fail(s,"snapshot write");return;}
 }
 g_free(row);cairo_surface_destroy(rgb);
 s->n++;if(s->n==3){fflush(stdout);gtk_main_quit();return;}
 g_strlcpy(s->phase,"selecting",sizeof(s->phase));
 char *script=g_strdup_printf("window.SintetThemePreviewSelect('%s'); true;",sintet_pages[s->n]);
 webkit_web_view_evaluate_javascript(s->view,script,-1,NULL,NULL,NULL,shot_selected,s);g_free(script);
}
static void shot_ready(GObject*source,GAsyncResult*result,gpointer state){
 SintetShot*s=state;GError*err=NULL;JSCValue*v=webkit_web_view_evaluate_javascript_finish(s->view,result,&err);
 char *status=v&&jsc_value_is_string(v)?jsc_value_to_string(v):NULL;
 if(v)g_object_unref(v);
 if(err){g_strlcpy(s->phase,err->message,sizeof(s->phase));g_error_free(err);}
 if(status){g_strlcpy(s->phase,status,sizeof(s->phase));g_free(status);}
 if(g_str_has_prefix(s->phase,"error:")){shot_fail(s,"preview script failed");return;}
 if(strcmp(s->phase,"ready")){s->pending=0;return;}
 g_strlcpy(s->phase,"snapshot requested",sizeof(s->phase));
 webkit_web_view_get_snapshot(s->view,WEBKIT_SNAPSHOT_REGION_VISIBLE,WEBKIT_SNAPSHOT_OPTIONS_NONE,NULL,shot_result,s);
}
static void shot_loaded(WebKitWebView*v,WebKitLoadEvent event,gpointer state){SintetShot*s=state;fprintf(stderr,"theme load event %d\n",event);if(event==WEBKIT_LOAD_COMMITTED || event==WEBKIT_LOAD_FINISHED)s->loaded=1;}
static gboolean shot_load_failed(WebKitWebView*v,WebKitLoadEvent event,const gchar*uri,GError*err,gpointer state){shot_fail(state,err?err->message:"load failed");return TRUE;}
static gboolean shot_tick(gpointer state){SintetShot*s=state;if(!s->loaded||s->pending)return G_SOURCE_CONTINUE;s->pending=1;
 webkit_web_view_evaluate_javascript(s->view,"document.documentElement.dataset.themePreviewError?'error:'+document.documentElement.dataset.themePreviewError:(document.documentElement.dataset.themePreviewReady==='true'?'ready':'waiting:'+document.readyState+':'+Boolean(window.SintetThemePreview)+':'+Boolean(window.SintetThemePreviewSelect))",-1,NULL,NULL,NULL,shot_ready,s);return G_SOURCE_CONTINUE;}
static gboolean shot_timeout(gpointer state){shot_fail((SintetShot*)state,"timed out");return G_SOURCE_REMOVE;}
static int sintet_theme_worker(const char*base,int w,int h){
 if(!gtk_init_check(NULL,NULL)){fprintf(stderr,"theme renderer: GTK display unavailable\n");return 2;}
 WebKitWebContext*context=webkit_web_context_new_ephemeral();
 WebKitSecurityManager*security=webkit_web_context_get_security_manager(context);
 webkit_security_manager_register_uri_scheme_as_secure(security,"sintet-preview");
 webkit_security_manager_register_uri_scheme_as_cors_enabled(security,"sintet-preview");
 webkit_web_context_register_uri_scheme(context,"sintet-preview",sintet_asset_request,NULL,NULL);
 GtkWidget*window=gtk_window_new(GTK_WINDOW_TOPLEVEL);gtk_window_set_title(GTK_WINDOW(window),"Sintet theme preview");gtk_window_set_default_size(GTK_WINDOW(window),w,h);gtk_window_set_decorated(GTK_WINDOW(window),FALSE);gtk_window_set_resizable(GTK_WINDOW(window),FALSE);gtk_window_set_skip_taskbar_hint(GTK_WINDOW(window),TRUE);gtk_window_set_skip_pager_hint(GTK_WINDOW(window),TRUE);gtk_window_set_accept_focus(GTK_WINDOW(window),FALSE);gtk_window_set_focus_on_map(GTK_WINDOW(window),FALSE);gtk_window_set_keep_below(GTK_WINDOW(window),TRUE);
 GtkWidget*widget=webkit_web_view_new_with_context(context);g_object_unref(context);
 WebKitSettings*settings=webkit_web_view_get_settings(WEBKIT_WEB_VIEW(widget));
 webkit_settings_set_hardware_acceleration_policy(settings,WEBKIT_HARDWARE_ACCELERATION_POLICY_NEVER);
 gtk_widget_set_size_request(widget,w,h);gtk_container_add(GTK_CONTAINER(window),widget);gtk_widget_show_all(window);
 SintetShot s={.view=WEBKIT_WEB_VIEW(widget),.w=w,.h=h};g_strlcpy(s.phase,"loading",sizeof(s.phase));
 g_signal_connect(widget,"decide-policy",G_CALLBACK(sintet_policy),&s);g_signal_connect(widget,"load-changed",G_CALLBACK(shot_loaded),&s);g_signal_connect(widget,"load-failed",G_CALLBACK(shot_load_failed),&s);
 g_timeout_add(125,shot_tick,&s);g_timeout_add_seconds(38,shot_timeout,&s);
 char *url=g_strconcat(base,sintet_pages[0],NULL);webkit_web_view_load_uri(s.view,url);g_free(url);gtk_main();return s.fail||s.n!=3 ? 3 : 0;
}
*/
import "C"
import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strings"
	"unsafe"

	"sintet/internal/sldcfg"
)

const nativeThemeURI = "sintet-preview://app/"

func themeAssetType(name string, data []byte) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".html":
		return "text/html; charset=utf-8"
	case ".json":
		return "application/json"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	case ".ttf":
		return "font/ttf"
	case ".svg":
		return "image/svg+xml"
	case ".webp":
		return "image/webp"
	case ".wasm":
		return "application/wasm"
	}
	if kind := mime.TypeByExtension(path.Ext(name)); kind != "" {
		return kind
	}
	return http.DetectContentType(data)
}
func storeNativeThemeAsset(name, kind string, data []byte) {
	p, m := C.CString(name), C.CString(kind)
	defer C.free(unsafe.Pointer(p))
	defer C.free(unsafe.Pointer(m))
	var ptr unsafe.Pointer
	if len(data) > 0 {
		ptr = unsafe.Pointer(&data[0])
	}
	C.sintet_register_asset(p, m, ptr, C.size_t(len(data)))
	runtime.KeepAlive(data)
}
func initNativeThemeAssets(pack sldcfg.Package, version string) error {
	frontend, err := fs.Sub(assets, "frontend")
	if err != nil {
		return err
	}
	source, err := fs.ReadFile(frontend, "index.html")
	if err != nil {
		return err
	}
	theme := pack.Settings
	if len(pack.Mascot) > 0 {
		ext, err := sldcfg.MascotExtension(pack.Mascot)
		if err != nil {
			return err
		}
		theme.MascotFile = "theme-mascot" + ext
		storeNativeThemeAsset("/custom-background/"+theme.MascotFile, "image/"+ext[1:], pack.Mascot)
	}
	if len(pack.Background) > 0 {
		theme.Background = "theme-preview.png"
		storeNativeThemeAsset("/custom-background/"+theme.Background, "image/png", pack.Background)
	}
	if len(pack.Font) > 0 {
		theme.FontFile = "theme-preview.ttf"
		storeNativeThemeAsset("/custom-background/"+theme.FontFile, "font/ttf", pack.Font)
	}
	payload, err := json.Marshal(map[string]any{"current": theme, "defaults": defaultAppearance(), "version": version, "native": true})
	if err != nil {
		return err
	}
	const injected = `<head><meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; media-src 'self' blob:; connect-src 'self'; object-src 'none'; base-uri 'none'"><script src="theme-preview-data.js"></script><script src="theme-preview.js"></script>`
	html := []byte(strings.Replace(string(source), "<head>", injected, 1))
	for _, screen := range themePreviewScreens {
		storeNativeThemeAsset("/"+screen, "text/html; charset=utf-8", html)
	}
	storeNativeThemeAsset("/theme-preview-data.js", "text/javascript; charset=utf-8", append([]byte("window.SintetThemePreview="), append(payload, ';')...))
	return fs.WalkDir(frontend, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if name == "index.html" || name == "theme-preview-data.js" {
			return nil
		}
		data, err := fs.ReadFile(frontend, name)
		if err != nil {
			return err
		}
		storeNativeThemeAsset("/"+name, themeAssetType(name, data), data)
		return nil
	})
}
func init() {
	if len(os.Args) != 3 || os.Args[1] != "--sintet-theme-worker" {
		return
	}
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, int64(sldcfg.MaxFile)+8))
	if err != nil {
		fmt.Fprintln(os.Stderr, "theme fixture read:", err)
		os.Exit(2)
	}
	pack, err := sldcfg.OpenDraft(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, "theme fixture invalid:", err)
		os.Exit(2)
	}
	runtime.LockOSThread()
	if err = initNativeThemeAssets(pack, os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "theme assets:", err)
		os.Exit(2)
	}
	addr := C.CString(nativeThemeURI)
	defer C.free(unsafe.Pointer(addr))
	os.Exit(int(C.sintet_theme_worker(addr, C.int(windowWidth), C.int(windowHeight))))
}
func nativeThemeAvailable() bool {
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}
func nativeThemeScreens(ctx context.Context, pack sldcfg.Package) ([]byte, error) {
	if !nativeThemeAvailable() {
		return nil, errors.New("Нет графической сессии для снимков темы")
	}
	local, err := sldcfg.MarshalDraft(pack)
	if err != nil {
		return nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, exe, "--sintet-theme-worker", currentReleaseLabel())
	cmd.Stdin = bytes.NewReader(local)
	cmd.Env = append(os.Environ(), "GDK_SCALE=1", "GDK_DPI_SCALE=1", "WEBKIT_DISABLE_DMABUF_RENDERER=1")
	out, e := cmd.Output()
	if e != nil {
		var failure *exec.ExitError
		if errors.As(e, &failure) && len(failure.Stderr) > 0 {
			return nil, fmt.Errorf("WebKitGTK: %w: %s", e, bytes.TrimSpace(failure.Stderr))
		}
		return nil, fmt.Errorf("WebKitGTK: %w", e)
	}
	out, e = encodeNativeThemeFrames(out)
	if e != nil {
		return nil, e
	}
	if e = checkNativeThemeFrames(out); e != nil {
		return nil, e
	}
	return out, nil
}

// The child streams actual WebKit snapshots as fixed-size RGB rows. JPEG is
// encoded locally with Go, independent of distro plugins and Glycin versions.
func encodeNativeThemeFrames(raw []byte) ([]byte, error) {
	stride := windowWidth * windowHeight * 3
	if len(raw) != stride*len(themePreviewScreens) {
		return nil, fmt.Errorf("unexpected RGB snapshot size: %d", len(raw))
	}
	var output bytes.Buffer
	for _, screen := range themePreviewScreens {
		im := image.NewRGBA(image.Rect(0, 0, windowWidth, windowHeight))
		frame := raw[:stride]
		raw = raw[stride:]
		for i, j := 0, 0; i < len(frame); i, j = i+3, j+4 {
			im.Pix[j] = frame[i]
			im.Pix[j+1] = frame[i+1]
			im.Pix[j+2] = frame[i+2]
			im.Pix[j+3] = 255
		}
		var encoded bytes.Buffer
		for _, quality := range []int{83, 75, 65, 55} {
			encoded.Reset()
			if e := jpeg.Encode(&encoded, im, &jpeg.Options{Quality: quality}); e != nil {
				return nil, e
			}
			if encoded.Len() <= 512<<10 {
				break
			}
		}
		if encoded.Len() == 0 || encoded.Len() > 512<<10 {
			return nil, fmt.Errorf("theme JPEG size exceeds limit: %s", screen)
		}
		if e := binary.Write(&output, binary.BigEndian, uint32(encoded.Len())); e != nil {
			return nil, e
		}
		output.Write(encoded.Bytes())
	}
	return output.Bytes(), nil
}

// Reject malformed, uniform or duplicated frames rather than publishing a blank/partial preview.
func checkNativeThemeFrames(out []byte) error {
	rem := out
	seen := map[[32]byte]bool{}
	for _, screen := range themePreviewScreens {
		if len(rem) < 4 {
			return fmt.Errorf("missing theme frame %s", screen)
		}
		n := int(binary.BigEndian.Uint32(rem))
		rem = rem[4:]
		if n < 1 || n > 512<<10 || n > len(rem) {
			return fmt.Errorf("bad theme frame size: %s", screen)
		}
		frame := rem[:n]
		rem = rem[n:]
		im, e := jpeg.Decode(bytes.NewReader(frame))
		if e != nil || im.Bounds().Dx() != windowWidth || im.Bounds().Dy() != windowHeight {
			return fmt.Errorf("invalid theme frame: %s", screen)
		}
		colors := map[uint32]bool{}
		for y := 0; y < windowHeight; y += 8 {
			for x := 0; x < windowWidth; x += 8 {
				r, g, b, _ := im.At(x, y).RGBA()
				colors[uint32((r>>12)<<8|(g>>12)<<4|(b>>12))] = true
			}
		}
		digest := sha256.Sum256(frame)
		if len(colors) < 4 || seen[digest] {
			return fmt.Errorf("blank or duplicate theme frame: %s", screen)
		}
		seen[digest] = true
	}
	if len(rem) != 0 {
		return errors.New("extra theme frame data")
	}
	return nil
}
