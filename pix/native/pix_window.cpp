#define WIN32_LEAN_AND_MEAN
#define NOMINMAX
#include <windows.h>
#include <gl/GL.h>
#include <objbase.h>
#include <algorithm>
#include <chrono>
#include <climits>
#include <cstdint>
#include <exception>
#include <mutex>
#include <string>
#include <vector>
#include "overlay.h"
#include "pix_renderer.h"

namespace {
using Clock=std::chrono::steady_clock;
constexpr int maxDisplaySize=512;
constexpr int renderSize=maxDisplaySize*2;
struct Placement {
 int x=0,y=0,size=136;
 bool enabled=false,reduced=false;
};
std::mutex commands;
Placement placement;
int pendingX=0,pendingY=0;
unsigned pendingReactions=0;
int pendingLookX=0,pendingLookY=0;
bool pendingLook=false;
int pendingXX=0,pendingXY=0,pendingYY=0;
bool pendingDeformation=false;
std::string pendingState;
HANDLE worker=nullptr,stopEvent=nullptr,readyEvent=nullptr,wakeEvent=nullptr;
HWND launcher=nullptr;
bool initialized=false;

void wake() { if (wakeEvent) SetEvent(wakeEvent); }
void CALLBACK launcherEvent(HWINEVENTHOOK,DWORD event,HWND hwnd,LONG object,LONG,DWORD,DWORD) {
 if (event==EVENT_SYSTEM_FOREGROUND || (hwnd==launcher && (event<=EVENT_SYSTEM_MINIMIZEEND || object==OBJID_WINDOW))) wake();
}

BOOL CALLBACK findLauncher(HWND hwnd,LPARAM output) {
 DWORD process=0;
 GetWindowThreadProcessId(hwnd,&process);
 if (process!=GetCurrentProcessId()) return TRUE;
 wchar_t className[32]{};
 GetClassNameW(hwnd,className,32);
 if (lstrcmpW(className,L"wailsWindow")!=0) return TRUE;
 *reinterpret_cast<HWND*>(output)=hwnd;
 return FALSE;
}

struct Surface {
 GLuint buffer=0,color=0,depth=0;
 void (APIENTRY *bind)(GLenum,GLuint)=nullptr;
 void (APIENTRY *deleteBuffer)(GLsizei,const GLuint*)=nullptr;
 bool initialize() {
  const auto generate=reinterpret_cast<void(APIENTRY*)(GLsizei,GLuint*)>(wglGetProcAddress("glGenFramebuffers"));
  bind=reinterpret_cast<decltype(bind)>(wglGetProcAddress("glBindFramebuffer"));
  deleteBuffer=reinterpret_cast<decltype(deleteBuffer)>(wglGetProcAddress("glDeleteFramebuffers"));
  const auto attach=reinterpret_cast<void(APIENTRY*)(GLenum,GLenum,GLenum,GLuint,GLint)>(wglGetProcAddress("glFramebufferTexture2D"));
  const auto status=reinterpret_cast<GLenum(APIENTRY*)(GLenum)>(wglGetProcAddress("glCheckFramebufferStatus"));
  if (!generate || !bind || !deleteBuffer || !attach || !status) return false;
  generate(1,&buffer);
  bind(0x8D40,buffer);
  glGenTextures(1,&color);
  glBindTexture(GL_TEXTURE_2D,color);
  glTexImage2D(GL_TEXTURE_2D,0,GL_RGBA8,renderSize,renderSize,0,GL_RGBA,GL_UNSIGNED_BYTE,nullptr);
  attach(0x8D40,0x8CE0,GL_TEXTURE_2D,color,0);
  glGenTextures(1,&depth);
  glBindTexture(GL_TEXTURE_2D,depth);
  glTexImage2D(GL_TEXTURE_2D,0,0x81A6,renderSize,renderSize,0,0x1902,GL_UNSIGNED_INT,nullptr);
  attach(0x8D40,0x8D00,GL_TEXTURE_2D,depth,0);
  return status(0x8D40)==0x8CD5;
 }
 void release() {
  if (buffer) deleteBuffer(1,&buffer);
  glDeleteTextures(1,&color);
  glDeleteTextures(1,&depth);
 }
};

class PixWindow {
 HWND window=nullptr, glWindow=nullptr;
 HMODULE instance=nullptr;
 HDC glDC=nullptr, bitmapDC=nullptr;
 HGLRC context=nullptr;
 HBITMAP bitmap=nullptr;
 HGDIOBJ oldBitmap=nullptr;
 void* pixels=nullptr;
 Surface surface;
 SintetPix::Renderer renderer;
 bool visible=false;
public:
 bool initialize() {
  GetModuleHandleExW(GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS|GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT,
   reinterpret_cast<LPCWSTR>(&findLauncher),&instance);
  WNDCLASSW pixelClass{};
  pixelClass.style=CS_OWNDC;
  pixelClass.lpfnWndProc=DefWindowProcW;
  pixelClass.hInstance=instance;
  pixelClass.lpszClassName=L"SintetPixGL";
  if (!RegisterClassW(&pixelClass) && GetLastError()!=ERROR_CLASS_ALREADY_EXISTS) return false;
  glWindow=CreateWindowExW(0,pixelClass.lpszClassName,L"",WS_POPUP,0,0,renderSize,renderSize,
   nullptr,nullptr,instance,nullptr);
  window=CreateWindowExW(WS_EX_LAYERED|WS_EX_TRANSPARENT|WS_EX_NOACTIVATE|WS_EX_TOOLWINDOW,L"STATIC",L"Sintet PIX",
   WS_POPUP,0,0,renderSize,renderSize,launcher,nullptr,instance,nullptr);
  if (!glWindow || !window) return false;
  glDC=GetDC(glWindow);
  PIXELFORMATDESCRIPTOR descriptor{};
  descriptor.nSize=sizeof(descriptor);
  descriptor.nVersion=1;
  descriptor.dwFlags=PFD_DRAW_TO_WINDOW|PFD_SUPPORT_OPENGL|PFD_DOUBLEBUFFER;
  descriptor.iPixelType=PFD_TYPE_RGBA;
  descriptor.cColorBits=32;
  descriptor.cAlphaBits=8;
  descriptor.cDepthBits=24;
  const int format=ChoosePixelFormat(glDC,&descriptor);
  if (!format || !SetPixelFormat(glDC,format,&descriptor)) return false;
  context=wglCreateContext(glDC);
  if (!context || !wglMakeCurrent(glDC,context)) return false;
  if (!renderer.initialize() || !surface.initialize()) return false;
  bitmapDC=CreateCompatibleDC(nullptr);
  return bitmapDC!=nullptr;
 }

 ~PixWindow() {
  if (context) {
   if (wglGetCurrentContext()==context) {
    surface.release();
    renderer.release();
    wglMakeCurrent(nullptr,nullptr);
   }
   wglDeleteContext(context);
  }
  if (oldBitmap) SelectObject(bitmapDC,oldBitmap);
  if (bitmap) DeleteObject(bitmap);
  if (bitmapDC) DeleteDC(bitmapDC);
  if (glDC) ReleaseDC(glWindow,glDC);
  if (glWindow) DestroyWindow(glWindow);
  if (window) DestroyWindow(window);
  if (instance) UnregisterClassW(L"SintetPixGL",instance);
 }

 bool resize(int size) {
  if (oldBitmap) SelectObject(bitmapDC,oldBitmap);
  if (bitmap) DeleteObject(bitmap);
  oldBitmap=nullptr;
  BITMAPINFO info{};
  info.bmiHeader.biSize=sizeof(info.bmiHeader);
  info.bmiHeader.biWidth=size;
  info.bmiHeader.biHeight=size;
  info.bmiHeader.biPlanes=1;
  info.bmiHeader.biBitCount=32;
  bitmap=CreateDIBSection(bitmapDC,&info,DIB_RGB_COLORS,&pixels,nullptr,0);
  if (!bitmap) return false;
  oldBitmap=SelectObject(bitmapDC,bitmap);
  return true;
 }

 void hide() {
  if (visible) ShowWindow(window,SW_HIDE);
  visible=false;
 }

 void move(POINT position) {
  SetWindowPos(window,nullptr,position.x,position.y,0,0,SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE|SWP_NOOWNERZORDER);
 }

 void present(POINT position,int size) {
  POINT source{};
  SIZE dimensions{size,size};
  BLENDFUNCTION blend{AC_SRC_OVER,0,255,AC_SRC_ALPHA};
  if (UpdateLayeredWindow(window,nullptr,&position,&dimensions,bitmapDC,&source,0,&blend,ULW_ALPHA) && !visible) {
   ShowWindow(window,SW_SHOWNOACTIVATE);
   visible=true;
  }
 }

 void paint(int size,double seconds,bool reduced) {
  // Exact 2x samples in premultiplied BGRA. Avoid a fractional box filter at high DPI.
  const int supersampled=size*2;
  glViewport(0,0,supersampled,supersampled);
  glClearColor(0,0,0,0);
  glClear(GL_COLOR_BUFFER_BIT|GL_DEPTH_BUFFER_BIT);
  renderer.draw(seconds,reduced);
  readback.resize(size_t(supersampled)*supersampled*4);
  glReadPixels(0,0,supersampled,supersampled,0x80E1,GL_UNSIGNED_BYTE,readback.data());
  auto* dst=static_cast<BYTE*>(pixels);
  const int stride=supersampled*4;
  for (int y=0;y<size;++y) {
   const BYTE* first=readback.data()+2*y*stride, *second=first+stride;
   for (int x=0;x<size;++x,first+=8,second+=8,dst+=4)
    for (int c=0;c<4;++c) dst[c]=static_cast<BYTE>((first[c]+first[c+4]+second[c]+second[c+4]+2)/4);
  }
 }

 void loop() {
  const auto start=Clock::now();
  const HANDLE timer=CreateWaitableTimerExW(nullptr,nullptr,CREATE_WAITABLE_TIMER_HIGH_RESOLUTION,TIMER_ALL_ACCESS);
  const auto foreground=SetWinEventHook(EVENT_SYSTEM_FOREGROUND,EVENT_SYSTEM_FOREGROUND,nullptr,launcherEvent,0,0,WINEVENT_OUTOFCONTEXT);
  const auto minimize=SetWinEventHook(EVENT_SYSTEM_MINIMIZESTART,EVENT_SYSTEM_MINIMIZEEND,nullptr,launcherEvent,GetCurrentProcessId(),0,WINEVENT_OUTOFCONTEXT);
  const auto visibility=SetWinEventHook(EVENT_OBJECT_SHOW,EVENT_OBJECT_HIDE,nullptr,launcherEvent,GetCurrentProcessId(),0,WINEVENT_OUTOFCONTEXT);
  POINT lastPosition{LONG_MIN,LONG_MIN};
  int size=0;
  bool lastReduced=false,dirty=true,validBitmap=false;
  auto nextFrame=start;
  while (WaitForSingleObject(stopEvent,0)!=WAIT_OBJECT_0) {
   MSG message;
   while (PeekMessageW(&message,nullptr,0,0,PM_REMOVE)) DispatchMessageW(&message);
   const auto now=Clock::now();
   Placement current;
   int dx,dy,lookX,lookY,xx,xy,yy;
   bool look,deformation;
   unsigned reactions;
   std::string state;
   {
    std::lock_guard<std::mutex> guard(commands);
    current=placement;
    dx=pendingX; dy=pendingY; reactions=pendingReactions;
    pendingX=pendingY=0;
    pendingReactions=0;
    look=pendingLook; lookX=pendingLookX; lookY=pendingLookY; pendingLook=false;
    deformation=pendingDeformation;xx=pendingXX;xy=pendingXY;yy=pendingYY;pendingDeformation=false;
    state.swap(pendingState);
   }
   const bool show=current.enabled && GetForegroundWindow()==launcher && IsWindowVisible(launcher) && !IsIconic(launcher);
   const double seconds=std::chrono::duration<double>(now-start).count();
   if (look) {renderer.look(lookX/1000.f,lookY/1000.f,seconds);dirty=true;}
   if (deformation) {renderer.deform(xx/10000.f,xy/10000.f,yy/10000.f);dirty=true;}
   if (!state.empty()) dirty=renderer.play(state.c_str(),seconds,current.reduced)||dirty;
   if (dx || dy) {renderer.rotate(static_cast<float>(dx),static_cast<float>(dy));dirty=true;}
   // Leave one decoded frame between visual poses, but preserve the click order
   // if multiple input events were queued during the same native frame.
   for (unsigned n=0;n<reactions;++n) {renderer.react(seconds);dirty=true;}
   if (!show) {
    hide();
    nextFrame=now+std::chrono::milliseconds(100);
   } else {
    POINT point{current.x,current.y};
    ClientToScreen(launcher,&point);
    if (size!=current.size || !bitmap) {
     validBitmap=false;
     if (resize(current.size)) size=current.size;
     dirty=true;
    }
    if (validBitmap && !visible) present(point,size);
    else if (visible && validBitmap && (point.x!=lastPosition.x || point.y!=lastPosition.y)) move(point);
    lastPosition=point;
    if (bitmap && (now>=nextFrame || !validBitmap)) {
     dirty=dirty || lastReduced!=current.reduced;
     const bool moving=renderer.moving(seconds,current.reduced);
     if (dirty || !validBitmap || moving || wasMoving) {
      paint(size,seconds,current.reduced);
      validBitmap=true;
      dirty=false;
      present(point,size);
     }
     wasMoving=moving;
     lastReduced=current.reduced;
     nextFrame=now+(moving?std::chrono::microseconds(16667):std::chrono::microseconds(40000));
    }
   }
   const auto remaining=nextFrame-Clock::now();
   LARGE_INTEGER due{};
   due.QuadPart=-std::max<int64_t>(1,std::chrono::duration_cast<std::chrono::nanoseconds>(remaining).count()/100);
   if (timer && SetWaitableTimer(timer,&due,0,nullptr,nullptr,FALSE)) {
    const HANDLE signals[]={stopEvent,wakeEvent,timer};
    MsgWaitForMultipleObjects(3,signals,FALSE,INFINITE,QS_ALLINPUT);
   } else {
    const HANDLE signals[]={stopEvent,wakeEvent};
    const auto wait=std::chrono::ceil<std::chrono::milliseconds>(remaining).count();
    MsgWaitForMultipleObjects(2,signals,FALSE,static_cast<DWORD>(std::max<int64_t>(1,wait)),QS_ALLINPUT);
   }
  }
  if (foreground) UnhookWinEvent(foreground);
  if (minimize) UnhookWinEvent(minimize);
  if (visibility) UnhookWinEvent(visibility);
  if (timer) CloseHandle(timer);
 }
private:
 bool wasMoving=false;
 std::vector<BYTE> readback;

};

DWORD WINAPI runPix(void*) {
 SetThreadDpiAwarenessContext(DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2);
 const HRESULT com=CoInitializeEx(nullptr,COINIT_MULTITHREADED);
 {
  PixWindow window;
  try { initialized=window.initialize(); }
  catch (const std::exception&) { initialized=false; }
  SetEvent(readyEvent);
  if (initialized) window.loop();
 }
 if (SUCCEEDED(com)) CoUninitialize();
 return 0;
}
}

extern "C" {
SINTET_API void WINAPI SintetPixStop();

SINTET_API BOOL WINAPI SintetPixStart() {
 if (worker) return initialized;
 EnumWindows(findLauncher,reinterpret_cast<LPARAM>(&launcher));
 if (!launcher) return FALSE;
 stopEvent=CreateEventW(nullptr,TRUE,FALSE,nullptr);
 readyEvent=CreateEventW(nullptr,TRUE,FALSE,nullptr);
 wakeEvent=CreateEventW(nullptr,FALSE,FALSE,nullptr);
 if (stopEvent && readyEvent && wakeEvent) worker=CreateThread(nullptr,0,runPix,nullptr,0,nullptr);
 if (worker) WaitForSingleObject(readyEvent,INFINITE);
 if (initialized) return TRUE;
 SintetPixStop();
 return FALSE;
}

SINTET_API void WINAPI SintetPixPlace(int x,int y,int size,int enabled,int reduced) {
 std::lock_guard<std::mutex> guard(commands);
 placement={x,y,std::clamp(size,1,maxDisplaySize),enabled!=0,reduced!=0};
 wake();
}

SINTET_API void WINAPI SintetPixInput(int dx,int dy,int react) {
 std::lock_guard<std::mutex> guard(commands);
 pendingX+=dx;
 pendingY+=dy;
 if (react && pendingReactions<32) ++pendingReactions;
 wake();
}

SINTET_API void WINAPI SintetPixLook(int x,int y) {
 std::lock_guard<std::mutex> guard(commands);
 pendingLookX=std::clamp(x,-1000,1000);pendingLookY=std::clamp(y,-1000,1000);
 pendingLook=true;
 wake();
}
SINTET_API void WINAPI SintetPixDeform(int xx,int xy,int yy) {
 std::lock_guard<std::mutex> guard(commands);
 pendingXX=std::clamp(xx,-1200,1200);pendingXY=std::clamp(xy,-1200,1200);pendingYY=std::clamp(yy,-1200,1200);
 pendingDeformation=true;
 wake();
}
SINTET_API void WINAPI SintetPixState(const char* name) {
 if (!name) return;
 std::lock_guard<std::mutex> guard(commands);
 pendingState=name;
 wake();
}

SINTET_API void WINAPI SintetPixStop() {
 if (worker) {
  SetEvent(stopEvent);
  WaitForSingleObject(worker,INFINITE);
  CloseHandle(worker);
  worker=nullptr;
 }
 if (stopEvent) CloseHandle(stopEvent);
 if (readyEvent) CloseHandle(readyEvent);
 if (wakeEvent) CloseHandle(wakeEvent);
 stopEvent=readyEvent=wakeEvent=nullptr;
 launcher=nullptr;
 initialized=false;
 placement={};
 pendingX=pendingY=0;
 pendingReactions=0;
 pendingLook=false;
 pendingLookX=pendingLookY=0;
 pendingState.clear();
}
}
