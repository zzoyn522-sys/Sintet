void closePanel(){
 if(!visible)return;
 glfwSetInputMode(game,GLFW_CURSOR,oldCursor);
 if(oldCursor==GLFW_CURSOR_DISABLED)glfwSetCursorPos(game,savedGameCursorX,savedGameCursorY);
 mouseResumeAfter=GetTickCount64()+80;
 ImGui::GetIO().AddFocusEvent(false);
 visible=false;
}
void openPanel(){
 visible=true;
 oldCursor=glfwGetInputMode(game,GLFW_CURSOR);
 glfwGetCursorPos(game,&savedGameCursorX,&savedGameCursorY);
 glfwSetInputMode(game,GLFW_CURSOR,GLFW_CURSOR_NORMAL);
 ImGui::GetIO().AddFocusEvent(true);
}
GLFWkeyfun onKey;
GLFWcharfun onChar;
GLFWcursorposfun onMove;
GLFWmousebuttonfun onButton;
GLFWscrollfun onScroll;
void keyEvent(GLFWwindow* w,int k,int scan,int action,int mods){
 static int swallowed=-1;
 if(w==game&&context){
  int hot=overlayHotkeyKey;
  if(hot==9)hot=GLFW_KEY_TAB;
  else if(hot>=112&&hot<=135)hot+=GLFW_KEY_F1-112;
  int mask=((overlayHotkeyMods&1)<<2)|(overlayHotkeyMods&2)|((overlayHotkeyMods&4)>>2);
  if(action==GLFW_PRESS){
   if(k==hot&&(mods&15)==mask){
    swallowed=k;
    if(visible)closePanel();else openPanel();
    return;
   }
   if(k==GLFW_KEY_F12&&(mods&15)==GLFW_MOD_CONTROL){swallowed=k;SintetScreenshot::Request();return;}
   if(visible&&k==GLFW_KEY_ESCAPE){
    swallowed=k;
    if(!selectedScreenshot.empty())selectedScreenshot.clear();
    else if(friendProfileOpen){friendProfileOpen=false;confirmFriendRemoval=false;}
    else closePanel();
    return;
   }
  }else if(k>=0&&k==swallowed){if(!action)swallowed=-1;return;}
  if(visible){
   auto& io=ImGui::GetIO();
   io.AddKeyEvent(ImGuiMod_Ctrl,mods&GLFW_MOD_CONTROL);
   io.AddKeyEvent(ImGuiMod_Shift,mods&GLFW_MOD_SHIFT);
   ImGuiKey key=ImGuiKey_None;
   switch(k){
    case GLFW_KEY_BACKSPACE:key=ImGuiKey_Backspace;break;
    case GLFW_KEY_DELETE:key=ImGuiKey_Delete;break;
    case GLFW_KEY_LEFT:key=ImGuiKey_LeftArrow;break;
    case GLFW_KEY_RIGHT:key=ImGuiKey_RightArrow;break;
    case GLFW_KEY_ENTER:key=ImGuiKey_Enter;break;
    default:if(k>='A'&&k<='Z')key=ImGuiKey(ImGuiKey_A+k-'A');
   }
   if(key!=ImGuiKey_None)io.AddKeyEvent(key,action!=GLFW_RELEASE);
   if(action!=GLFW_RELEASE)return;
  }
 }
 if(onKey)onKey(w,k,scan,action,mods);
}
void charEvent(GLFWwindow* w,unsigned ch){
 if(visible&&game==w)ImGui::GetIO().AddInputCharacter(ch);
 else if(onChar)onChar(w,ch);
}
void moveEvent(GLFWwindow* w,double x,double y){
 if(onMove&&(!visible&&GetTickCount64()>=mouseResumeAfter))onMove(w,x,y);
}
void buttonEvent(GLFWwindow* w,int b,int action,int mods){
 if(visible&&game==w){
  if(b>=0&&b<5)ImGui::GetIO().AddMouseButtonEvent(b,action!=0);
  if(action)return;
 }
 if(onButton)onButton(w,b,action,mods);
}
void scrollEvent(GLFWwindow* w,double x,double y){
 if(visible&&game==w)ImGui::GetIO().AddMouseWheelEvent(x,y);
 else if(onScroll)onScroll(w,x,y);
}
void* glfwSymbol(const char* name){
 static void* lib=dlopen("libglfw.so.3",RTLD_NOW|RTLD_NOLOAD);
 return lib?dlsym(lib,name):nullptr;
}
void stopOverlay(){
 stopping=true;
 SintetSocial::Stop();
 SintetMedia::Stop();
 SintetAudio::Stop();
 SintetScreenshot::Stop();
}
bool startOverlay(){
 sessionStarted=GetTickCount64();
 window=game;
 SintetOverlayStyle::Load();
 context=ImGui::CreateContext();
 auto& io=ImGui::GetIO();
 io.IniFilename=io.LogFilename=nullptr;
 linuxNewFrame();
 interfaceScale=overlayScale(io.DisplaySize);
 fontRasterScale=std::max(SintetOverlayStyle::preview?1.25f:1.2f,interfaceScale);
 io.FontGlobalScale=interfaceScale/fontRasterScale;
 auto font=[&](int size,bool bold){
  for(auto path:{linuxEnv(L"SINTET_OVERLAY_FONT"),std::string("/usr/share/fonts/truetype/dejavu/DejaVuSans")+(bold?"-Bold.ttf":".ttf"),std::string("/usr/share/fonts/dejavu-sans-fonts/DejaVuSans.ttf"),std::string("/usr/share/fonts/TTF/DejaVuSans.ttf")}){
   if(!path.empty()&&access(path.c_str(),R_OK)==0)
    if(auto f=io.Fonts->AddFontFromFileTTF(path.c_str(),size*fontRasterScale,nullptr,io.Fonts->GetGlyphRangesCyrillic()))return f;
  }
  return io.Fonts->AddFontDefault();
 };
 io.FontDefault=font(20,false);
 headingFont=font(22,true);
 titleFont=font(29,true);
 applyStyle();
 if(!ImGui_ImplOpenGL3_Init("#version 150"))return false;
 auto& platform=ImGui::GetPlatformIO();
 platform.Platform_SetClipboardTextFn=[](ImGuiContext*,const char* text){glfwSetClipboardString(game,text);};
 platform.Platform_GetClipboardTextFn=[](ImGuiContext*){return glfwGetClipboardString(game);};
 if(auto gpu=glGetString(GL_RENDERER))gpuRenderer=(const char*)gpu;
 if(SintetOverlayStyle::preview)return true;
 loadGameProfile();
 SintetWidgets::LoadPreferences();
 if(SintetOverlayStyle::style.miniPlayer)applyMiniPlayerMode(SintetOverlayStyle::style.miniPlayer);
 openLobbyOnStart=environmentText(L"SINTET_OVERLAY_OPEN_LOBBY")=="true";
 std::atexit(stopOverlay);
 SintetSocial::Start();SintetScreenshot::Start();SintetMedia::Start();SintetAudio::Start();
 return true;
}
// Minecraft caches its GL state. Preserve the additional bindings touched
// outside the ImGui backend, including pixel transfer buffers used by mods.
struct GameState {
 GLint read,draw,tex,unit,pack,unpack,viewport[4],values[8];
 GLboolean scissor,srgb,mask[4];
 GLenum stores[8]={GL_PACK_ALIGNMENT,GL_PACK_ROW_LENGTH,GL_PACK_SKIP_ROWS,GL_PACK_SKIP_PIXELS,
 GL_UNPACK_ALIGNMENT,GL_UNPACK_ROW_LENGTH,GL_UNPACK_SKIP_ROWS,GL_UNPACK_SKIP_PIXELS};
 GameState(){
  glGetIntegerv(GL_READ_FRAMEBUFFER_BINDING,&read);glGetIntegerv(GL_DRAW_FRAMEBUFFER_BINDING,&draw);
  glBindFramebuffer(GL_FRAMEBUFFER,0);
  glGetIntegerv(GL_VIEWPORT,viewport);
  glGetIntegerv(GL_ACTIVE_TEXTURE,&unit);glActiveTexture(GL_TEXTURE0);
  glGetIntegerv(GL_TEXTURE_BINDING_2D,&tex);
  glGetIntegerv(GL_PIXEL_PACK_BUFFER_BINDING,&pack);glBindBuffer(GL_PIXEL_PACK_BUFFER,0);
  glGetIntegerv(GL_PIXEL_UNPACK_BUFFER_BINDING,&unpack);glBindBuffer(GL_PIXEL_UNPACK_BUFFER,0);
  for(int i=0;i<8;i++){glGetIntegerv(stores[i],values+i);glPixelStorei(stores[i],i%4?0:1);}
  glGetBooleanv(GL_COLOR_WRITEMASK,mask);glColorMask(1,1,1,1);
  scissor=glIsEnabled(GL_SCISSOR_TEST);srgb=glIsEnabled(GL_FRAMEBUFFER_SRGB);glDisable(GL_FRAMEBUFFER_SRGB);
 }
 ~GameState(){
  glBindFramebuffer(GL_READ_FRAMEBUFFER,read);glBindFramebuffer(GL_DRAW_FRAMEBUFFER,draw);
  glViewport(viewport[0],viewport[1],viewport[2],viewport[3]);
  glBindTexture(GL_TEXTURE_2D,tex);glActiveTexture(unit);
  glBindBuffer(GL_PIXEL_PACK_BUFFER,pack);glBindBuffer(GL_PIXEL_UNPACK_BUFFER,unpack);
  for(int i=0;i<8;i++)glPixelStorei(stores[i],values[i]);
  glColorMask(mask[0],mask[1],mask[2],mask[3]);
  if(scissor)glEnable(GL_SCISSOR_TEST);
  if(srgb)glEnable(GL_FRAMEBUFFER_SRGB);
 }
};
