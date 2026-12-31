// Private, pipe-driven helper. No launcher account, IPC credentials, audio or game process.
extern "C" int SintetLinuxOverlayPreviewMain(){
 try {
  // Bounded 16:9 framebuffer sizes; the launcher controls the selected bucket.
  if(const char* width=std::getenv("SINTET_PREVIEW_WIDTH")){
   char* end=nullptr;long n=std::strtol(width,&end,10);
   if(end&&!*end&&(n==704||n==960||n==1280||n==1600||n==1920)){
    previewWidth=int(n);previewHeight=previewWidth*9/16;
   }
  }
  if(!glfwInit())return 2;
  glfwWindowHint(GLFW_VISIBLE,GLFW_FALSE);
  glfwWindowHint(GLFW_CONTEXT_VERSION_MAJOR,3);glfwWindowHint(GLFW_CONTEXT_VERSION_MINOR,2);
  glfwWindowHint(GLFW_OPENGL_PROFILE,GLFW_OPENGL_CORE_PROFILE);
  game=glfwCreateWindow(previewWidth,previewHeight,"Sintet preview",nullptr,nullptr);
  if(!game){glfwTerminate();return 3;}
  glfwMakeContextCurrent(game);
  int actualW=0,actualH=0;glfwGetFramebufferSize(game,&actualW,&actualH);
  if(actualW<previewWidth||actualH<previewHeight){
   std::fprintf(stderr,"Preview framebuffer %dx%d is smaller than %dx%d\n",actualW,actualH,previewWidth,previewHeight);
   glfwDestroyWindow(game);glfwTerminate();return 3;
  }
  SintetOverlayStyle::preview=true;previewEmbedded=true;visible=true;
  if(!startOverlay()){glfwTerminate();return 4;}
  auto& io=ImGui::GetIO();io.AddFocusEvent(true);
  SintetWidgets::ResetPreview();
   applyMiniPlayerMode(SintetOverlayStyle::style.miniPlayer);
  previewSocial={};previewSocial.enabled=true;previewSocial.gameReady=true;previewSocial.preGameLobby=true;
  previewSocial.self={"preview","Player"};
  previewSocial.quality.ping=24;previewSocial.quality.level="good";previewSocial.serverPing=42;
  previewSocial.friends={{{"alex","Alex"},"accepted","world"},{{"steve","Steve"},"accepted","launcher"}};
  const auto scene=SintetPreviewScene::Load();
  GLuint bg=0;glGenFramebuffers(1,&bg);
  glBindFramebuffer(GL_READ_FRAMEBUFFER,bg);
  glFramebufferTexture2D(GL_READ_FRAMEBUFFER,GL_COLOR_ATTACHMENT0,GL_TEXTURE_2D,scene.texture,0);
  bool canBlit=scene.texture&&glCheckFramebufferStatus(GL_READ_FRAMEBUFFER)==GL_FRAMEBUFFER_COMPLETE;
  glBindFramebuffer(GL_FRAMEBUFFER,0);
  std::vector<unsigned char> rgba(previewWidth*previewHeight*4);
  if(std::fwrite("READY\n",1,6,stdout)!=6||std::fflush(stdout)!=0)return 5;
  char line[512];
  while(std::fgets(line,sizeof(line),stdin)){
   std::string cmd(line);if(!cmd.empty()&&cmd.back()=='\n')cmd.pop_back();
   if(cmd=="F"){
    glfwPollEvents();glBindFramebuffer(GL_FRAMEBUFFER,0);glDrawBuffer(GL_BACK);
    glViewport(0,0,previewWidth,previewHeight);glClearColor(.12f,.17f,.21f,1);glClear(GL_COLOR_BUFFER_BIT);
    if(canBlit){
     glBindFramebuffer(GL_READ_FRAMEBUFFER,bg);glReadBuffer(GL_COLOR_ATTACHMENT0);
     glBlitFramebuffer(0,0,scene.width,scene.height,0,previewHeight,previewWidth,0,GL_COLOR_BUFFER_BIT,GL_LINEAR);
     glBindFramebuffer(GL_READ_FRAMEBUFFER,0);
    }
    drawOverlayFrame();
    glReadBuffer(GL_BACK);glPixelStorei(GL_PACK_ALIGNMENT,1);
    glReadPixels(0,0,previewWidth,previewHeight,GL_RGBA,GL_UNSIGNED_BYTE,rgba.data());
    if(std::fwrite(rgba.data(),1,rgba.size(),stdout)!=rgba.size()||std::fflush(stdout)!=0)break;
   }else if(cmd.rfind("S ",0)==0){
    SintetOverlayStyle::Appearance style;
    if(!SintetOverlayStyle::Parse(cmd.c_str()+2,style))return 6;
    if(SintetOverlayStyle::style.miniPlayer!=style.miniPlayer)applyMiniPlayerMode(style.miniPlayer);
    SintetOverlayStyle::style=style;
   }else if(cmd.rfind("E ",0)==0){
    int kind,x,y,value;
    if(std::sscanf(cmd.c_str()+2,"%d %d %d %d",&kind,&x,&y,&value)!=4)continue;
    x=std::clamp(x,0,previewWidth-1);y=std::clamp(y,0,previewHeight-1);
    if(kind>=0&&kind<=2)io.AddMousePosEvent(x,y);
    if(kind==1||kind==2)io.AddMouseButtonEvent(0,kind==1);
    if(kind==3)io.AddMouseWheelEvent(0,std::clamp(value,-1200,1200)/120.f);
    if(kind==4){io.AddMousePosEvent(-FLT_MAX,-FLT_MAX);io.AddMouseButtonEvent(0,false);}
   }else if(cmd=="Q")break;
  }
  glDeleteFramebuffers(1,&bg);
  ImGui_ImplOpenGL3_Shutdown();ImGui::DestroyContext(context);
  glfwDestroyWindow(game);glfwTerminate();
  return 0;
 }catch(...){return 7;}
}
