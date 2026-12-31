param([ValidateSet('go','native','tests','windows','package')][string]$Part)
$ErrorActionPreference='Stop'
$here=Split-Path -Parent $PSScriptRoot
Set-Location $here
$base=if($env:SINTET_CROSS_ROOT){$env:SINTET_CROSS_ROOT}else{Join-Path (Split-Path -Parent $here) 'linux-alpha\build'}
$go=Join-Path $env:USERPROFILE 'go\pkg\mod\golang.org\toolchain@v0.0.1-go1.27.4.windows-amd64\bin\go.exe'
$py=Join-Path $env:LOCALAPPDATA 'Programs\Python\Python312\python.exe'
$zig=Join-Path $base 'tool\ziglang\zig.exe'
$env:GOTOOLCHAIN='local';$env:GOPROXY='off'; $env:GOFLAGS='-buildvcs=false'
$env:GOOS='linux';$env:GOARCH='amd64';$env:CGO_ENABLED='1'
$env:CC=Join-Path $base 'cc.cmd';$env:PKG_CONFIG=Join-Path $base 'pkg.cmd'
$env:ZIG_GLOBAL_CACHE_DIR=Join-Path $here 'build\zig-cache';$env:ZIG_LOCAL_CACHE_DIR=Join-Path $here 'build\zig-local'
$style='-tags=production,webkit2_41'
function ok {if($LASTEXITCODE -ne 0){throw "Build failed: $LASTEXITCODE"}}
if($Part -eq 'go'){&$go build $style -trimpath -ldflags '-s -w' -o build/sintet .; ok}
if($Part -eq 'tests'){
 &$go test -c $style -o build/app.test .; ok
 $overlay=@(); if($env:SINTET_QA_OVERLAY){$overlay=@("-overlay",$env:SINTET_QA_OVERLAY)}; &$go test @overlay -c $style -o build/launcher.test ./internal/launcher; ok
 &$go test -c $style -o build/discord.test ./internal/discordpresence; ok
}
if($Part -eq 'windows'){
 $env:GOOS='windows';$env:CGO_ENABLED='0'
 &$go build -tags production -trimpath -ldflags '-s -w' -o build/compat-windows.exe .; ok
}
if($Part -eq 'native'){
 $inc=(Join-Path $base 'root\usr\include').Replace('\','/')
 $lib=(Join-Path $base 'root\usr\lib\x86_64-linux-gnu').Replace('\','/')
 $incflags=@("-I$inc","-I$inc/x86_64-linux-gnu","-I$inc/cairo","-I$inc/gdk-pixbuf-2.0","-I$inc/glib-2.0","-I$lib/glib-2.0/include")
 $src=@('native/render.cpp','native/social.cpp','native/widgets.cpp','native/linux/services.cpp','native/vendor/imgui/imgui.cpp','native/vendor/imgui/imgui_draw.cpp','native/vendor/imgui/imgui_tables.cpp','native/vendor/imgui/imgui_widgets.cpp','native/vendor/imgui/backends/imgui_impl_opengl3.cpp')
 $libs=@((Join-Path $base 'libglfw.so'),"$lib/libepoxy.so.0.0.0","$lib/libcairo.so","$lib/libgio-2.0.so","$lib/libgobject-2.0.so","$lib/libglib-2.0.so","$lib/libgdk_pixbuf-2.0.so")
 &$zig c++ -target x86_64-linux-gnu.2.36 -std=c++17 -pthread -Inative -Inative/vendor/imgui @incflags -shared -fPIC -O2 -s '-Wl,-z,defs' '-Wl,-rpath,$ORIGIN' '-Wl,-soname,libsintet-glfw.so' -o build/libsintet-glfw.so @src @libs -ldl -lm;ok
 &$zig c++ -target x86_64-linux-gnu.2.36 -std=c++17 -O2 native/linux/preview_host.cpp -s '-Wl,-rpath,$ORIGIN' -Lbuild -l:libsintet-glfw.so -o build/sintet-overlay-preview;ok
}
if($Part -eq 'package'){&$py packaging/linux/package.py;ok}
