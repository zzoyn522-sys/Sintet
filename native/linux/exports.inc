// Return LWJGL's own previous callback, including during glfwFreeCallbacks.
#define FORWARD_CALLBACK(name,type,saved,handler) \
extern "C" type name(GLFWwindow* w,type cb){ \
 static auto set=reinterpret_cast<decltype(&name)>(glfwSymbol(#name)); \
 if(!set)return nullptr; \
 if(!game&&cb)game=w; \
 if(w!=game)return set(w,cb); \
 auto prior=set(w,cb?handler:nullptr); \
 if(prior==handler)prior=saved; \
 saved=cb;return prior; \
}
FORWARD_CALLBACK(glfwSetKeyCallback,GLFWkeyfun,onKey,keyEvent)
FORWARD_CALLBACK(glfwSetCharCallback,GLFWcharfun,onChar,charEvent)
FORWARD_CALLBACK(glfwSetCursorPosCallback,GLFWcursorposfun,onMove,moveEvent)
FORWARD_CALLBACK(glfwSetMouseButtonCallback,GLFWmousebuttonfun,onButton,buttonEvent)
FORWARD_CALLBACK(glfwSetScrollCallback,GLFWscrollfun,onScroll,scrollEvent)
#undef FORWARD_CALLBACK

extern "C" void glfwSwapBuffers(GLFWwindow* w){
 static auto swap=reinterpret_cast<decltype(&glfwSwapBuffers)>(glfwSymbol("glfwSwapBuffers"));
 if(!stopping&&w==game&&onKey&&glfwGetCurrentContext()==w){
  try{
   GameState restore;
   if(!context&&!startOverlay())stopping=true;
   if(!stopping)drawOverlayFrame();
  }catch(...){if(visible)closePanel();stopping=true;}
 }
 if(swap)swap(w);
}
