#include <epoxy/gl.h>
#define GLFW_INCLUDE_NONE
#include <GLFW/glfw3.h>
#include <algorithm>
#include <array>
#include <cmath>
#include <cstdio>
#include <vector>
#include "../native/linux/blur.h"

static bool check(bool condition,const char* detail){
 if(!condition)std::fprintf(stderr,"FAIL: %s\n",detail);
 return condition;
}
static bool fixture(int requestedSamples){
 glfwWindowHint(GLFW_VISIBLE,GLFW_FALSE);
 glfwWindowHint(GLFW_CONTEXT_VERSION_MAJOR,3);glfwWindowHint(GLFW_CONTEXT_VERSION_MINOR,2);
 glfwWindowHint(GLFW_OPENGL_PROFILE,GLFW_OPENGL_CORE_PROFILE);
 glfwWindowHint(GLFW_ALPHA_BITS,8);glfwWindowHint(GLFW_SAMPLES,requestedSamples);
 GLFWwindow* window=glfwCreateWindow(128,96,"acrylic fixture",nullptr,nullptr);
 if(!window)return check(false,"cannot create core context");
 glfwMakeContextCurrent(window);
 GLint samples=0;glGetIntegerv(GL_SAMPLES,&samples);
 bool good=check(requestedSamples==0?samples==0:samples>=requestedSamples,"requested MSAA not available");
 int w=0,h=0;glfwGetFramebufferSize(window,&w,&h);
 glViewport(0,0,w,h);glDrawBuffer(GL_BACK);glReadBuffer(GL_BACK);
 glEnable(GL_SCISSOR_TEST);
 // Alternate opaque-color RGB values but leave the scene alpha zero.
 for(int y=0;y<h;y+=8)for(int x=0;x<w;x+=8){
  const float value=((x/8+y/8)&1)?1.f:0.f;
  glScissor(x,y,std::min(8,w-x),std::min(8,h-y));glClearColor(value,value,value,0);glClear(GL_COLOR_BUFFER_BIT);
 }
 glDisable(GL_SCISSOR_TEST);
 // Set caller state sentinels that the blur must override and restore.
 GLuint callerFbo=0,callerTex=0,vao=0,pbo=0;
 glGenTextures(1,&callerTex);glActiveTexture(GL_TEXTURE1);glBindTexture(GL_TEXTURE_2D,callerTex);
 glTexImage2D(GL_TEXTURE_2D,0,GL_RGBA8,4,4,0,GL_RGBA,GL_UNSIGNED_BYTE,nullptr);
 glGenFramebuffers(1,&callerFbo);glBindFramebuffer(GL_FRAMEBUFFER,callerFbo);
 glFramebufferTexture2D(GL_FRAMEBUFFER,GL_COLOR_ATTACHMENT0,GL_TEXTURE_2D,callerTex,0);
 glDrawBuffer(GL_COLOR_ATTACHMENT0);glReadBuffer(GL_COLOR_ATTACHMENT0);
 glGenVertexArrays(1,&vao);glBindVertexArray(vao);
 glGenBuffers(1,&pbo);glBindBuffer(GL_PIXEL_UNPACK_BUFFER,pbo);glBufferData(GL_PIXEL_UNPACK_BUFFER,64,nullptr,GL_STATIC_DRAW);
 glEnable(GL_SCISSOR_TEST);glScissor(0,0,1,1);glEnable(GL_BLEND);glEnable(GL_DEPTH_TEST);
 glEnable(GL_CULL_FACE);glEnable(GL_RASTERIZER_DISCARD);glPolygonMode(GL_FRONT_AND_BACK,GL_LINE);
 glColorMask(GL_FALSE,GL_TRUE,GL_FALSE,GL_FALSE);
 good &= check(glGetError()==GL_NO_ERROR,"fixture preparation GL error");
 Backdrop backdrop;
 GLuint blurred=backdrop.capture(0,0,w,h,48.f);
 good &= check(blurred!=0,"capture failed");
 good &= check(glGetError()==GL_NO_ERROR,"capture caused GL error");
 GLint v=0;
 glGetIntegerv(GL_READ_FRAMEBUFFER_BINDING,&v);good &= check(v==static_cast<GLint>(callerFbo),"read FBO changed");
 glGetIntegerv(GL_DRAW_FRAMEBUFFER_BINDING,&v);good &= check(v==static_cast<GLint>(callerFbo),"draw FBO changed");
 glGetIntegerv(GL_ACTIVE_TEXTURE,&v);good &= check(v==GL_TEXTURE1,"active texture changed");
 glGetIntegerv(GL_TEXTURE_BINDING_2D,&v);good &= check(v==static_cast<GLint>(callerTex),"texture changed");
 glGetIntegerv(GL_VERTEX_ARRAY_BINDING,&v);good &= check(v==static_cast<GLint>(vao),"VAO changed");
 glGetIntegerv(GL_PIXEL_UNPACK_BUFFER_BINDING,&v);good &= check(v==static_cast<GLint>(pbo),"unpack buffer changed");
 GLint modes[2]{};glGetIntegerv(GL_POLYGON_MODE,modes);good &= check(modes[0]==GL_LINE,"polygon mode changed");
 GLboolean mask[4]{};glGetBooleanv(GL_COLOR_WRITEMASK,mask);
 good &= check(!mask[0]&&mask[1]&&!mask[2]&&!mask[3],"color mask changed");
 good &= check(glIsEnabled(GL_SCISSOR_TEST)&&glIsEnabled(GL_BLEND)&&glIsEnabled(GL_DEPTH_TEST)&&glIsEnabled(GL_CULL_FACE)&&glIsEnabled(GL_RASTERIZER_DISCARD),"render flags changed");
 if(blurred){
  glActiveTexture(GL_TEXTURE0);glBindTexture(GL_TEXTURE_2D,blurred);
  GLint bw=0,bh=0;glGetTexLevelParameteriv(GL_TEXTURE_2D,0,GL_TEXTURE_WIDTH,&bw);glGetTexLevelParameteriv(GL_TEXTURE_2D,0,GL_TEXTURE_HEIGHT,&bh);
  good &= check(bw==w/2&&bh==h/2,"unexpected blur texture size");
  if(bw>0&&bh>0){
   std::vector<unsigned char> rgba(bw*bh*4);
   glGetTexImage(GL_TEXTURE_2D,0,GL_RGBA,GL_UNSIGNED_BYTE,rgba.data());
   int lo=255,hi=0;long sum=0;int count=0;bool opaque=true;
   for(int y=bh/4;y<3*bh/4;++y)for(int x=bw/4;x<3*bw/4;++x){
    auto* pixel=&rgba[(y*bw+x)*4];lo=std::min(lo,static_cast<int>(pixel[0]));hi=std::max(hi,static_cast<int>(pixel[0]));
    sum+=pixel[0];++count;opaque=opaque&&pixel[3]==255;
   }
   const int mean=count?sum/count:0;
   good &= check(opaque,"blurred scene alpha is not opaque");
   good &= check(mean>100&&mean<155&&hi-lo<40,"checkerboard was not blurred");
   std::printf("samples=%d alpha=%s mean=%d contrast=%d\n",samples,opaque?"opaque":"transparent",mean,hi-lo);
  }
 }
 glBindFramebuffer(GL_FRAMEBUFFER,0);glBindBuffer(GL_PIXEL_UNPACK_BUFFER,0);
 backdrop.release();glDeleteFramebuffers(1,&callerFbo);glDeleteTextures(1,&callerTex);glDeleteVertexArrays(1,&vao);glDeleteBuffers(1,&pbo);
 glfwDestroyWindow(window);
 return good;
}
int main(){
 if(!glfwInit()){std::fprintf(stderr,"GLFW initialization failed\n");return 2;}
 const bool single=fixture(0),multisampled=fixture(4);
 glfwTerminate();return single&&multisampled?0:1;
}
