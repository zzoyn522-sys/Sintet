#define WIN32_LEAN_AND_MEAN
#define NOMINMAX
#include <windows.h>
#include <gl/GL.h>
#include <objbase.h>
#include <cmath>
#include <cstdio>
#include <fstream>
#include <stdexcept>
#include <string>
#include <vector>
#include "pix_animation.h"
#include "pix_renderer.h"
#include "pix_game.h"
#include "imgui.h"

using namespace SintetPix;
void require(bool ok,const char* message) { if (!ok) throw std::runtime_error(message); }
template<class T> T read(std::istream& stream) {
 T value{};
 stream.read(reinterpret_cast<char*>(&value),sizeof(value));
 require(bool(stream),"Truncated PIX asset");
 return value;
}
float distance(Vec a,Vec b) { const Vec d=a-b;return std::max({std::abs(d.x),std::abs(d.y),std::abs(d.z)}); }
void same(const std::vector<Pose>& a,const std::vector<Pose>& b) {
 for (size_t i=0;i<a.size();++i) {
  require(distance(a[i].position,b[i].position)<.0001f,"Position reset");
  require(distance(angleDelta(a[i].rotation-b[i].rotation),{})<.001f,"Rotation reset");
  require(distance(a[i].scale,b[i].scale)<.0001f,"Scale reset");
 }
}
int main() {
 try {
  std::ifstream f("native/bin/pix-model.bin",std::ios::binary);
  require(read<unsigned>(f)==0x33584950,"Missing PIX3 header");
  std::vector<Pose> rest;
  const auto nodes=read<unsigned>(f);
  unsigned receivers=0, emitters=0, eyes=0, headband=0;
  for (unsigned i=0;i<nodes;++i) {
   read<int>(f);
   rest.push_back({read<Vec>(f),read<Vec>(f),read<Vec>(f)});
   read<unsigned>(f);
   const auto material=read<unsigned>(f);
   if(material==1)++receivers;
   if(material==2)++eyes;
   if(material==5||material==6)++headband;
   read<Vec>(f);
   if(read<float>(f)>0)++emitters;
   const auto vertices=read<unsigned>(f),indices=read<unsigned>(f);
   f.seekg(static_cast<std::streamoff>(vertices)*32+static_cast<std::streamoff>(indices)*4,std::ios::cur);
  }
  require(receivers==1 && emitters>=7 && eyes>=2 && headband==2,"Missing PIX material or contact-light anchors");
  std::vector<Clip> clips;
  const auto count=read<unsigned>(f);
  for (unsigned i=0;i<count;++i) {
   Clip clip;
   clip.name.resize(read<unsigned>(f));
   f.read(clip.name.data(),clip.name.size());
   clip.mode=read<unsigned>(f);
   clip.duration=read<float>(f);
   const auto tracks=read<unsigned>(f);
   for (unsigned j=0;j<tracks;++j) {
    Track t{read<unsigned>(f),read<unsigned>(f),{}};
    const auto frames=read<unsigned>(f);
    for (unsigned k=0;k<frames;++k) t.keys.push_back(read<Key>(f));
    clip.tracks.push_back(std::move(t));
   }
   clips.push_back(std::move(clip));
  }
  require(count==32 && clips.front().name=="Idle","Expected 32 production clips including wake and game animations");
  std::vector<std::string> clicks;
  std::vector<Pose> before,after;
  for (const auto& clip:clips) if(clip.name.rfind("click_",0)==0)clicks.push_back(clip.name);
  require(clicks.size()==10,"Expected 10 click clips");
  for (const auto& a:clicks) for (const auto& b:clicks) for (double interval:{.05,.15,.25,.40,.55}) {
   PoseMixer mixer(clips,rest);
   require(mixer.play(a,1.,false),"Missing click");
   mixer.draw(1.+interval,false,before);
   require(mixer.play(b,1.+interval,false),"Missing next click");
   mixer.draw(1.+interval,false,after);
   same(before,after);
   mixer.draw(3.,false,before);
   PoseMixer idle(clips,rest);
   idle.draw(3.,false,after);
   same(before,after);
  }
  for (size_t i=1;i<clips.size();++i) if(clips[i].name.rfind("click_",0)!=0) {
   PoseMixer mixer(clips,rest);
   mixer.draw(1.,false,before);
   require(mixer.play(clips[i].name,1.,false),"Missing state");
   mixer.draw(1.,false,after);
   same(before,after);
   mixer.draw(1.15,false,before);
   require(mixer.play("Idle",1.15,false),"Missing Idle");
   mixer.draw(1.15,false,after);
   same(before,after);
   mixer.draw(3.,false,before);
   PoseMixer idle(clips,rest);
   idle.draw(3.,false,after);
   same(before,after);
  }
  // Real OpenGL draw against the DLL's packaged geometry and both atlas resources.
  const auto com=CoInitializeEx(nullptr,COINIT_MULTITHREADED);
  HWND hwnd=CreateWindowExW(0,L"STATIC",L"PIX OpenGL test",WS_POPUP,0,0,200,200,nullptr,nullptr,GetModuleHandleW(nullptr),nullptr);
  require(hwnd!=nullptr,"Cannot create test surface");
  HDC dc=GetDC(hwnd);
  PIXELFORMATDESCRIPTOR pf{};
  pf.nSize=sizeof(pf);pf.nVersion=1;pf.dwFlags=PFD_DRAW_TO_WINDOW|PFD_SUPPORT_OPENGL;
  pf.iPixelType=PFD_TYPE_RGBA;pf.cColorBits=32;pf.cDepthBits=24;
  const int fmt=ChoosePixelFormat(dc,&pf);
  require(fmt && SetPixelFormat(dc,fmt,&pf),"Cannot choose OpenGL pixel format");
  const auto gl=wglCreateContext(dc);
  require(gl && wglMakeCurrent(dc,gl),"Cannot initialize WGL");
  Renderer renderer;
  require(renderer.initialize(),"PIX renderer or packaged resources failed to load");
  glViewport(0,0,200,200);
  double now=.0;
  for (const auto& clip:clips) {
   renderer.play(clip.name.c_str(),now,false);
   glClearColor(0,0,0,0);glClear(GL_COLOR_BUFFER_BIT|GL_DEPTH_BUFFER_BIT);
   renderer.draw(now+.40,false);
   std::vector<unsigned char> frame(200*200*4);
   glReadPixels(0,0,200,200,GL_RGBA,GL_UNSIGNED_BYTE,frame.data());
   require(glGetError()==GL_NO_ERROR,"OpenGL draw produced an error");
   size_t color=0;
   for(size_t i=0;i<frame.size();i+=4) if(frame[i]||frame[i+1]||frame[i+2])++color;
   require(color>200,"PIX draw produced no visible model");
   now+=clip.duration+.5;
  }
  renderer.play("Idle",now,false);
  const auto frameAt=[&](double t){
   glClear(GL_COLOR_BUFFER_BIT|GL_DEPTH_BUFFER_BIT);
   renderer.draw(t,false);
   std::vector<unsigned char> result(200*200*4);
   glReadPixels(0,0,200,200,GL_RGBA,GL_UNSIGNED_BYTE,result.data());
   require(glGetError()==GL_NO_ERROR,"Elastic PIX OpenGL draw produced an error");
   return result;
  };
  const auto span=[&](const std::vector<unsigned char>& pixels){
   int left=200,right=0;
   for(int y=0;y<200;++y)for(int x=0;x<200;++x){
    const int i=(y*200+x)*4;
    if(pixels[i]||pixels[i+1]||pixels[i+2]){left=std::min(left,x);right=std::max(right,x);}
   }
   return right-left;
  };
  const auto neutral=frameAt(now+.5);
  renderer.deform(.082f,0,-.046f);
  require(span(frameAt(now+.5))>=span(neutral)+6,"Fast horizontal drag should visibly stretch the whole model");
  renderer.deform(0,0,0);
  require(frameAt(now+.5)==neutral,"Resetting the elastic warp must restore the exact neutral frame");
  now+=2.;
  for(const auto& clip:clips){
   if(clip.name.rfind("intro_",0)!=0&&clip.name.rfind("appear_",0)!=0&&clip.name.rfind("disappear_",0)!=0)continue;
   renderer.play(clip.name.c_str(),now,false,true);
   for(int step=0;step<=8;++step){
    glClear(GL_COLOR_BUFFER_BIT|GL_DEPTH_BUFFER_BIT);
    renderer.draw(now+step*clip.duration/8,false,SintetPixGame::framing);
    std::vector<unsigned char> pixels(200*200*4);
    glReadPixels(0,0,200,200,GL_RGBA,GL_UNSIGNED_BYTE,pixels.data());
    for(int edge=0;edge<200;++edge){
     const auto drawsColor=[&](int x,int y){
      return pixels[(y*200+x)*4]||pixels[(y*200+x)*4+1]||pixels[(y*200+x)*4+2];
     };
     require(!drawsColor(edge,0)&&!drawsColor(edge,199)&&!drawsColor(0,edge)&&!drawsColor(199,edge),
      "A Minecraft PIX animation reached the edge of the frame");
    }
   }
   now+=clip.duration+1.;
  }
  renderer.release();
  const auto gui=ImGui::CreateContext();
  auto& ui=ImGui::GetIO();
  ui.IniFilename=nullptr;
  ui.DisplaySize={800,600};
  unsigned char* fontPixels=nullptr;
  int fontWidth=0,fontHeight=0;
  ui.Fonts->GetTexDataAsRGBA32(&fontPixels,&fontWidth,&fontHeight);
  wchar_t tempDirectory[MAX_PATH]{},pinFile[MAX_PATH]{};
  require(GetTempPathW(MAX_PATH,tempDirectory)>0&&GetTempFileNameW(tempDirectory,L"PIX",0,pinFile),
   "Cannot create a temporary PIX pin path");
  DeleteFileW(pinFile);
  SetEnvironmentVariableW(L"SINTET_OVERLAY_PIX_PIN_FILE",pinFile);
  require(SintetPixGame::Start(),"PIX game render target failed to initialize");
  SintetPixGame::OpenChat();
  require(SintetPixGame::ChatOpen(),"PIX game chat did not open");
  ImGui::NewFrame();
  SintetPixGame::Draw(false);
  ImGui::Render();
  require(ImGui::GetDrawData()->TotalVtxCount>0 && glGetError()==GL_NO_ERROR,
   "PIX game chat or render target did not draw");
  SintetPixGame::CloseChat();
  require(!SintetPixGame::ChatOpen(),"PIX game chat did not close");
  const auto editFrame=[&]{
   ImGui::NewFrame();
   SintetPixGame::Draw(true);
   ImGui::Render();
  };
  ui.AddMousePosEvent(720,444);
  editFrame();
  const auto clickPix=[&]{
   ui.AddMouseButtonEvent(0,true);
   editFrame();
   ui.AddMouseButtonEvent(0,false);
   editFrame();
  };
  clickPix();
  const bool savedPin=GetFileAttributesW(pinFile)!=INVALID_FILE_ATTRIBUTES;
  clickPix();
  const bool removedPin=GetFileAttributesW(pinFile)==INVALID_FILE_ATTRIBUTES;
  DeleteFileW(pinFile);
  SetEnvironmentVariableW(L"SINTET_OVERLAY_PIX_PIN_FILE",nullptr);
  require(savedPin&&removedPin,"A click on PIX in the overlay should pin and unpin it");
  SintetPixGame::Stop();
  ImGui::DestroyContext(gui);
  wglMakeCurrent(nullptr,nullptr);wglDeleteContext(gl);ReleaseDC(hwnd,dc);DestroyWindow(hwnd);
  if(SUCCEEDED(com))CoUninitialize();
  std::puts("PIX native: 32 rendered clips, game chat and overlay target passed");
 }catch(const std::exception& e){std::fprintf(stderr,"PIX native: %s\n",e.what());return 1;}
}
