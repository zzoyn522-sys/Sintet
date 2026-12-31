#define WIN32_LEAN_AND_MEAN
#define NOMINMAX
#include <windows.h>
#include <objbase.h>
#include <gl/GL.h>
#include <algorithm>
#include <array>
#include <cfloat>
#include <cstdint>
#include <string>
#include <string_view>
#include "imgui.h"
#include "language.h"
#include "pix_renderer.h"
#include "pix_game.h"

namespace SintetPixGame {
namespace {
constexpr int textureSize=512;
constexpr GLenum framebufferTarget=0x8D40, framebufferBinding=0x8CA6;
constexpr std::array appearances={"appear_soft_smile","appear_peek_wink","appear_surprised_pop"};
constexpr std::array disappearances={"disappear_sleepy_sink","disappear_wink_glide","disappear_smile_hop"};
enum class Phase { Hidden, Intro, Appearing, Showing, Disappearing };
SintetPix::Renderer renderer;
Phase phase=Phase::Hidden;
GLuint buffer=0,color=0,depth=0;
void (APIENTRY *bindBuffer)(GLenum,GLuint)=nullptr;
void (APIENTRY *deleteBuffer)(GLsizei,const GLuint*)=nullptr;
void (APIENTRY *generateMipmap)(GLenum)=nullptr;
bool ready=false,chat=false,focus=false,editingLastFrame=false;
bool pinned=false,dragMoved=false,replyReacted=false;
double phaseEnd=0,replyStarted=0,nextPaint=0;
size_t appearIndex=0,disappearIndex=0,replyIndex=0;
ImVec2 anchor{.82f,.62f};
char message[801]{};
std::string reply;
std::wstring pinPath;
enum class Drag { None, Move, Rotate };
Drag drag=Drag::None;
double timeNow(){return GetTickCount64()*.001;}

bool createTarget(){
 const auto generate=reinterpret_cast<void(APIENTRY*)(GLsizei,GLuint*)>(wglGetProcAddress("glGenFramebuffers"));
 bindBuffer=reinterpret_cast<decltype(bindBuffer)>(wglGetProcAddress("glBindFramebuffer"));
 deleteBuffer=reinterpret_cast<decltype(deleteBuffer)>(wglGetProcAddress("glDeleteFramebuffers"));
 generateMipmap=reinterpret_cast<decltype(generateMipmap)>(wglGetProcAddress("glGenerateMipmap"));
 const auto attach=reinterpret_cast<void(APIENTRY*)(GLenum,GLenum,GLenum,GLuint,GLint)>(wglGetProcAddress("glFramebufferTexture2D"));
 const auto status=reinterpret_cast<GLenum(APIENTRY*)(GLenum)>(wglGetProcAddress("glCheckFramebufferStatus"));
 if(!generate||!bindBuffer||!deleteBuffer||!generateMipmap||!attach||!status)return false;
 GLint previous=0;
 glGetIntegerv(framebufferBinding,&previous);
 glPushAttrib(GL_TEXTURE_BIT);
 generate(1,&buffer);
 bindBuffer(framebufferTarget,buffer);
 glGenTextures(1,&color);
 glBindTexture(GL_TEXTURE_2D,color);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MIN_FILTER,GL_LINEAR_MIPMAP_LINEAR);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MAG_FILTER,GL_LINEAR);
 glTexImage2D(GL_TEXTURE_2D,0,GL_RGBA8,textureSize,textureSize,0,GL_RGBA,GL_UNSIGNED_BYTE,nullptr);
 generateMipmap(GL_TEXTURE_2D);
 attach(framebufferTarget,0x8CE0,GL_TEXTURE_2D,color,0);
 glGenTextures(1,&depth);
 glBindTexture(GL_TEXTURE_2D,depth);
 glTexImage2D(GL_TEXTURE_2D,0,0x81A6,textureSize,textureSize,0,GL_DEPTH_COMPONENT,GL_UNSIGNED_INT,nullptr);
 attach(framebufferTarget,0x8D00,GL_TEXTURE_2D,depth,0);
 const bool ok=status(framebufferTarget)==0x8CD5;
 bindBuffer(framebufferTarget,previous);
 glPopAttrib();
 return ok;
}

void play(Phase next,const char* clip,double now,bool cut=false){
 renderer.play(clip,now,false,cut);
 phase=next;
 phaseEnd=now+renderer.duration(clip);
 nextPaint=0;
}

void show(double now){
 if(phase==Phase::Hidden||phase==Phase::Disappearing)
  play(Phase::Appearing,appearances[appearIndex++%appearances.size()],now,phase==Phase::Hidden);
}

void paint(double now){
 GLint previous=0;
 glGetIntegerv(framebufferBinding,&previous);
 glPushAttrib(GL_VIEWPORT_BIT|GL_ENABLE_BIT|GL_COLOR_BUFFER_BIT|GL_DEPTH_BUFFER_BIT|GL_TEXTURE_BIT);
 bindBuffer(framebufferTarget,buffer);
 glViewport(0,0,textureSize,textureSize);
 glDisable(GL_SCISSOR_TEST);
 glColorMask(GL_TRUE,GL_TRUE,GL_TRUE,GL_TRUE);
 glDepthMask(GL_TRUE);
 glClearColor(0,0,0,0);
 glClear(GL_COLOR_BUFFER_BIT|GL_DEPTH_BUFFER_BIT);
 renderer.draw(now,false,framing);
 bindBuffer(framebufferTarget,previous);
 glBindTexture(GL_TEXTURE_2D,color);
 generateMipmap(GL_TEXTURE_2D);
 glPopAttrib();
}

void blendPix(const ImDrawList*,const ImDrawCmd*){
 // The color and opacity were filtered together across the transparent edge.
 glBlendFunc(GL_ONE,GL_ONE_MINUS_SRC_ALPHA);
}

void loadPin(){
 const DWORD size=GetEnvironmentVariableW(L"SINTET_OVERLAY_PIX_PIN_FILE",nullptr,0);
 pinPath.resize(size);
 const DWORD length=size?GetEnvironmentVariableW(L"SINTET_OVERLAY_PIX_PIN_FILE",pinPath.data(),size):0;
 pinPath.resize(length<size?length:0);
 const DWORD attributes=pinPath.empty()?INVALID_FILE_ATTRIBUTES:GetFileAttributesW(pinPath.c_str());
 pinned=attributes!=INVALID_FILE_ATTRIBUTES&&!(attributes&FILE_ATTRIBUTE_DIRECTORY);
}

void togglePin(){
 pinned=!pinned;
 if(pinPath.empty())return;
 if(!pinned){DeleteFileW(pinPath.c_str());return;}
 const auto file=CreateFileW(pinPath.c_str(),GENERIC_WRITE,FILE_SHARE_READ,nullptr,OPEN_ALWAYS,FILE_ATTRIBUTE_NORMAL,nullptr);
 if(file!=INVALID_HANDLE_VALUE)CloseHandle(file);
}

std::string chooseReply(){
 wchar_t lower[sizeof(message)]{};
 const int count=MultiByteToWideChar(CP_UTF8,0,message,-1,lower,static_cast<int>(std::size(lower)));
 if(count<=1)return {};
 CharLowerBuffW(lower,count-1);
 const std::wstring_view phrase(lower,count-1);
 const auto begin=phrase.find_first_not_of(L" \t\r\n");
 if(begin==phrase.npos)return {};
 const auto text=phrase.substr(begin);
 const auto contains=[&](const auto& words){
  return std::any_of(words.begin(),words.end(),[&](const wchar_t* word){return text.find(word)!=text.npos;});
 };
 if(contains(std::array{L"привет",L"привіт",L"здравствуй",L"hello",L"hola",L"olá"})||
    text==L"hi"||text.rfind(L"hi ",0)==0||text.rfind(L"hi!",0)==0)return OverlayText("Привет! Я PIX.");
 if(contains(std::array{L"спасибо",L"дякую",L"thank",L"gracias",L"obrigad"}))return OverlayText("Всегда пожалуйста!");
 constexpr std::array replies={"Я тут! Чем займёмся?","Хочешь посмотреть, как я умею подмигивать?","Мне нравится здесь чилить. А тебе?"};
 return OverlayText(replies[replyIndex++%replies.size()]);
}

size_t utf8Prefix(std::string_view text,size_t characters){
 size_t bytes=0;
 while(characters>0&&bytes<text.size()){
  --characters;
  ++bytes;
  while(bytes<text.size()&&(static_cast<unsigned char>(text[bytes])&0xC0)==0x80)++bytes;
 }
 return bytes;
}

float ease(double elapsed,double duration){
 const float progress=static_cast<float>(std::clamp(elapsed/duration,0.,1.));
 return 1.f-(1.f-progress)*(1.f-progress)*(1.f-progress);
}

void drawReply(double now,ImVec2 position,ImVec2 display,float side,float scale,bool entryBelow,float entryY,float entryHeight){
 if(reply.empty())return;
 const double elapsed=now-replyStarted;
 const double typed=std::max(0.,(elapsed-.54)/.032);
 const size_t visible=utf8Prefix(reply,static_cast<size_t>(typed)+(elapsed>=.54?1:0));
 const size_t letters=std::count_if(reply.begin(),reply.end(),[](unsigned char c){return (c&0xC0)!=0x80;});
 const double deadline=.54+.032*letters+6.8;
 if(elapsed>=deadline){reply.clear();return;}
 const float opacity=1-ease(elapsed-(deadline-.18),.18);
 const float margin=8.f*scale,width=std::min(220.f*scale,display.x-2*margin);
 const float textWidth=width-22.f*scale;
 if(textWidth<=0)return;
 auto* draw=ImGui::GetForegroundDrawList();
 auto* font=ImGui::GetFont();
 const float fontSize=ImGui::GetFontSize();
 const float height=std::max(44.f*scale,font->CalcTextSizeA(fontSize,FLT_MAX,textWidth,reply.c_str()).y+18.f*scale);
 const float x=std::clamp(position.x+side*.64f-width*.5f,margin,display.x-width-margin);
 const float top=position.y+side*.12f,bottom=position.y+side*.88f;
 float y=entryBelow?top-height-23.f*scale:bottom+23.f*scale;
 if(y<margin||y+height>display.y-margin)y=entryBelow?entryY+entryHeight+18.f*scale:entryY-height-18.f*scale;
 y=std::clamp(y,margin,std::max(margin,display.y-height-margin));
 const bool above=y+height*.5f<position.y+side*.5f;
 const float edge=above?y+height:y;
 const float trailX=std::clamp(position.x+side*.60f,x+14.f*scale,x+width-20.f*scale);
 for(int i=0;i<3;++i){
  const float bubble=ease(elapsed-i*.075,.22)*opacity;
  if(bubble<=0)continue;
  const float radius=(2.5f+i)*scale*bubble;
  const ImVec2 center{trailX+i*6.f*scale,edge+(above?1.f:-1.f)*(20.f-i*6.f)*scale};
  draw->AddCircleFilled(center,radius,IM_COL32(76,76,76,static_cast<int>(220*bubble)));
 }
 if(elapsed<.410)return;
 const float alpha=ease(elapsed-.410,.18)*opacity;
 y+=(above?1.f:-1.f)*5.f*scale*(1.f-ease(elapsed-.410,.24));
 const ImVec2 start{x,y},end{x+width,y+height};
 draw->AddRectFilled({x,y+3.f*scale},{end.x,end.y+3.f*scale},IM_COL32(0,0,0,static_cast<int>(65*alpha)),14.f*scale);
 draw->AddRectFilled(start,end,IM_COL32(32,32,32,static_cast<int>(244*alpha)),14.f*scale);
 draw->AddRect(start,end,IM_COL32(255,255,255,static_cast<int>(34*alpha)),14.f*scale);
 draw->AddText(font,fontSize,{x+11.f*scale,y+9.f*scale},IM_COL32(237,237,237,static_cast<int>(255*alpha)),
  reply.data(),reply.data()+visible,textWidth);
}
}

bool Start(){
 if(ready)return true;
 const HRESULT com=CoInitializeEx(nullptr,COINIT_MULTITHREADED);
 ready=(SUCCEEDED(com)||com==RPC_E_CHANGED_MODE)&&renderer.initialize()&&createTarget();
 if(SUCCEEDED(com))CoUninitialize();
 if(!ready){Stop();return false;}
 loadPin();
 play(Phase::Intro,"intro_grass_block",timeNow(),true);
 return true;
}

void Stop(){
 if(buffer)deleteBuffer(1,&buffer);
 glDeleteTextures(1,&color);
 glDeleteTextures(1,&depth);
 renderer.release();
 buffer=color=depth=0;
 ready=chat=false;
 phase=Phase::Hidden;
}

bool Available(){return ready;}
bool ChatOpen(){return chat;}
void OpenChat(){
 if(!ready)return;
 chat=focus=true;
 show(timeNow());
 if(phase==Phase::Showing)renderer.react(timeNow());
}
void CloseChat(){
 chat=false;
 if(!reply.empty()&&!replyReacted&&phase==Phase::Showing)renderer.play("Idle",timeNow(),false);
 reply.clear();
}

void Draw(bool editing){
 if(!ready)return;
 const double now=timeNow();
 const bool wanted=editing||chat||pinned;
 if(editing&&!editingLastFrame)show(now);
 editingLastFrame=editing;
 if(!wanted&&(phase==Phase::Showing||phase==Phase::Appearing))
  play(Phase::Disappearing,disappearances[disappearIndex++%disappearances.size()],now);
 if(now>=phaseEnd){
  if(phase==Phase::Intro||phase==Phase::Appearing){
   if(wanted)play(Phase::Showing,"Idle",now);
   else play(Phase::Disappearing,disappearances[disappearIndex++%disappearances.size()],now);
  }else if(phase==Phase::Disappearing)phase=Phase::Hidden;
 }
 if(phase==Phase::Hidden)return;
 if(!reply.empty()&&!replyReacted&&now>=replyStarted+.410){
  replyReacted=true;
  if(phase==Phase::Showing){
   renderer.play("Idle",now,false);
   renderer.react(now);
  }
 }
 const auto& io=ImGui::GetIO();
 const float side=std::clamp(io.DisplaySize.y*.25f,115.f,245.f);
 const ImVec2 display=io.DisplaySize;
 ImVec2 position{std::clamp(anchor.x*display.x,0.f,std::max(0.f,display.x-side)),
  std::clamp(anchor.y*display.y,0.f,std::max(0.f,display.y-side))};
 if(editing){
  ImGui::SetNextWindowPos(position);
  ImGui::SetNextWindowSize({side,side});
  ImGui::PushStyleVar(ImGuiStyleVar_WindowPadding,ImVec2(0,0));
  if(ImGui::Begin("##PIX-edit",nullptr,ImGuiWindowFlags_NoDecoration|ImGuiWindowFlags_NoBackground|
    ImGuiWindowFlags_NoSavedSettings|ImGuiWindowFlags_NoMove|ImGuiWindowFlags_NoNav)){
   const bool clicked=ImGui::InvisibleButton("##pix-grab",{side,side},ImGuiButtonFlags_MouseButtonLeft|ImGuiButtonFlags_MouseButtonRight);
   if(ImGui::IsItemActivated()){
    drag=(ImGui::IsMouseDown(ImGuiMouseButton_Right)||io.KeyShift)?Drag::Rotate:Drag::Move;
    dragMoved=false;
   }
   if(clicked&&drag==Drag::Move&&!dragMoved)togglePin();
   const auto button=drag==Drag::Rotate&&ImGui::IsMouseDown(ImGuiMouseButton_Right)?ImGuiMouseButton_Right:ImGuiMouseButton_Left;
   if(ImGui::IsItemActive())dragMoved=dragMoved||ImGui::IsMouseDragging(button,4.f);
   if(ImGui::IsItemActive()&&dragMoved){
    if(drag==Drag::Rotate)renderer.rotate(io.MouseDelta.x,io.MouseDelta.y);
    if(drag==Drag::Move){
     position.x=std::clamp(position.x+io.MouseDelta.x,0.f,std::max(0.f,display.x-side));
     position.y=std::clamp(position.y+io.MouseDelta.y,0.f,std::max(0.f,display.y-side));
     anchor={position.x/display.x,position.y/display.y};
    }
   }
   if(ImGui::IsItemHovered()&&!ImGui::IsItemActive())ImGui::SetTooltip("%s",OverlayText(pinned?"Открепить PIX":"Закрепить PIX"));
   if(!ImGui::IsItemActive())drag=Drag::None;
  }
  ImGui::End();
  ImGui::PopStyleVar();
 }
 if(now>=nextPaint){
  paint(now);
  nextPaint=std::max(now,nextPaint+1./60.);
 }
 auto* foreground=ImGui::GetForegroundDrawList();
 foreground->AddCallback(blendPix,nullptr);
 foreground->AddImage((ImTextureID)(intptr_t)color,position,
  {position.x+side,position.y+side},{0,1},{1,0});
 foreground->AddCallback(ImDrawCallback_ResetRenderState,nullptr);
 if(!chat)return;
 const float scale=std::clamp(ImGui::GetFontSize()/15.f,.8f,1.6f);
 const float margin=8.f*scale,width=std::min(242.f*scale,display.x-2*margin);
 const float button=34.f*scale,height=button+10.f*scale;
 if(width<=button+25.f*scale)return;
 const float x=std::clamp(position.x+(side-width)*.5f,margin,display.x-width-margin);
 const float bottom=position.y+side*.88f,top=position.y+side*.12f;
 const bool entryBelow=bottom+height+margin<=display.y||top-height<margin;
 const float y=std::clamp(entryBelow?bottom:top-height,margin,std::max(margin,display.y-height-margin));
 ImGui::SetNextWindowPos({x,y});
 ImGui::SetNextWindowSize({width,height});
 ImGui::PushStyleVar(ImGuiStyleVar_WindowRounding,16.f*scale);
 ImGui::PushStyleVar(ImGuiStyleVar_WindowBorderSize,1.f);
 ImGui::PushStyleVar(ImGuiStyleVar_WindowPadding,{5.f*scale,5.f*scale});
 ImGui::PushStyleVar(ImGuiStyleVar_FrameRounding,11.f*scale);
 ImGui::PushStyleVar(ImGuiStyleVar_FramePadding,{5.f*scale,(button-ImGui::GetFontSize())*.5f});
 ImGui::PushStyleColor(ImGuiCol_WindowBg,IM_COL32(32,32,32,239));
 ImGui::PushStyleColor(ImGuiCol_Border,IM_COL32(255,255,255,28));
 ImGui::PushStyleColor(ImGuiCol_FrameBg,IM_COL32(0,0,0,0));
 ImGui::PushStyleColor(ImGuiCol_Button,IM_COL32(237,237,237,255));
 ImGui::PushStyleColor(ImGuiCol_ButtonHovered,IM_COL32(255,255,255,255));
 ImGui::PushStyleColor(ImGuiCol_ButtonActive,IM_COL32(207,207,207,255));
 if(ImGui::Begin("##PIX-chat",nullptr,ImGuiWindowFlags_NoDecoration|ImGuiWindowFlags_NoMove|ImGuiWindowFlags_NoSavedSettings)){
  ImGui::SetNextItemWidth(width-button-15.f*scale);
  if(focus){ImGui::SetKeyboardFocusHere();focus=false;}
  const bool enter=ImGui::InputTextWithHint("##PIX-message",OverlayText("Написать PIX"),message,sizeof(message),
    ImGuiInputTextFlags_EnterReturnsTrue);
  ImGui::SameLine(0,5.f*scale);
  const bool send=ImGui::Button("##PIX-send",{button,button});
  auto* draw=ImGui::GetWindowDrawList();
  const auto buttonPos=ImGui::GetItemRectMin();
  const ImVec2 center{buttonPos.x+button*.5f,buttonPos.y+button*.5f};
  const ImU32 ink=IM_COL32(21,21,21,255);
  draw->AddLine({center.x,center.y+5.f*scale},{center.x,center.y-5.f*scale},ink,1.5f*scale);
  const ImVec2 arrow[]={{center.x-4.f*scale,center.y-scale},{center.x,center.y-5.f*scale},{center.x+4.f*scale,center.y-scale}};
  draw->AddPolyline(arrow,3,ink,0,1.5f*scale);
  if(ImGui::IsItemHovered())ImGui::SetTooltip("%s",OverlayText("Отправить"));
  if((enter||send)&&message[0]){
   auto answer=chooseReply();
   if(!answer.empty()){
    reply=std::move(answer);
    replyStarted=now;
    replyReacted=false;
    message[0]=0;
    focus=true;
    if(phase==Phase::Showing)renderer.play("Thinking",now,false);
   }
  }
 }
 ImGui::End();
 ImGui::PopStyleColor(6);
 ImGui::PopStyleVar(5);
 drawReply(now,position,display,side,scale,entryBelow,y,height);
}
}
