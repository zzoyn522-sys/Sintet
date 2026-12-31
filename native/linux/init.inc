void linuxNewFrame(){
 auto& io=ImGui::GetIO();
 int w,h,x,y;
 glfwGetFramebufferSize(game,&w,&h);
 glfwGetWindowSize(game,&x,&y);
 io.DisplaySize=ImVec2(w,h);
 static double last=glfwGetTime();
 double now=glfwGetTime();
 io.DeltaTime=std::clamp(float(now-last),.001f,.1f);
 last=now;
 if(SintetOverlayStyle::preview){io.DisplaySize=ImVec2(previewWidth,previewHeight);io.DisplayFramebufferScale=ImVec2(1,1);return;}
 if(visible&&x&&y){
  double a,b;
  glfwGetCursorPos(game,&a,&b);
  io.AddMousePosEvent(a*w/x,b*h/y);
 }else io.AddMousePosEvent(-FLT_MAX,-FLT_MAX);
}
