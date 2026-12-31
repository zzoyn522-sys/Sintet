#include <epoxy/gl.h>
#define GLFW_INCLUDE_NONE
#include <GLFW/glfw3.h>
#include <algorithm>
#include <array>
#include <cmath>
#include <cstdio>
#include <limits>
#include <vector>
#include "../native/linux/blur.h"

static bool require(bool condition,const char* detail){
 if(!condition)std::fprintf(stderr,"FAIL: %s\n",detail);
 return condition;
}

static GLuint makeProgram(){
 const char* vertex="#version 150\nvoid main(){gl_Position=vec4(0,0,0,1);}";
 const char* fragment="#version 150\nout vec4 color;void main(){color=vec4(1);}";
 GLuint vs=glCreateShader(GL_VERTEX_SHADER),fs=glCreateShader(GL_FRAGMENT_SHADER);
 glShaderSource(vs,1,&vertex,nullptr);glCompileShader(vs);
 glShaderSource(fs,1,&fragment,nullptr);glCompileShader(fs);
 GLuint p=glCreateProgram();glAttachShader(p,vs);glAttachShader(p,fs);glLinkProgram(p);
 GLint linked=0;glGetProgramiv(p,GL_LINK_STATUS,&linked);
 glDeleteShader(vs);glDeleteShader(fs);
 if(!linked){glDeleteProgram(p);return 0;}return p;
}

struct Caller {
 GLuint readFbo=0,drawFbo=0,readTex=0,drawTex=0,unit0=0,unit3=0,vao=0,program=0,sampler=0;
 bool hasSampler=false;
 static bool target(GLuint& fbo,GLuint& tex){
  glGenTextures(1,&tex);glBindTexture(GL_TEXTURE_2D,tex);
  glTexImage2D(GL_TEXTURE_2D,0,GL_RGBA8,8,8,0,GL_RGBA,GL_UNSIGNED_BYTE,nullptr);
  glGenFramebuffers(1,&fbo);glBindFramebuffer(GL_FRAMEBUFFER,fbo);
  glFramebufferTexture2D(GL_FRAMEBUFFER,GL_COLOR_ATTACHMENT0,GL_TEXTURE_2D,tex,0);
  glReadBuffer(GL_COLOR_ATTACHMENT0);glDrawBuffer(GL_COLOR_ATTACHMENT0);
  return glCheckFramebufferStatus(GL_FRAMEBUFFER)==GL_FRAMEBUFFER_COMPLETE;
 }
 bool setup(){
  bool good=target(readFbo,readTex)&&target(drawFbo,drawTex);
  glBindFramebuffer(GL_READ_FRAMEBUFFER,0);glReadBuffer(GL_FRONT);
  glBindFramebuffer(GL_READ_FRAMEBUFFER,readFbo);glBindFramebuffer(GL_DRAW_FRAMEBUFFER,drawFbo);
  glActiveTexture(GL_TEXTURE0);glGenTextures(1,&unit0);glBindTexture(GL_TEXTURE_2D,unit0);
  hasSampler=epoxy_gl_version()>=33||epoxy_has_gl_extension("GL_ARB_sampler_objects");
  if(hasSampler){glGenSamplers(1,&sampler);glSamplerParameteri(sampler,GL_TEXTURE_MIN_FILTER,GL_NEAREST);glBindSampler(0,sampler);}
  glActiveTexture(GL_TEXTURE3);glGenTextures(1,&unit3);glBindTexture(GL_TEXTURE_2D,unit3);
  glGenVertexArrays(1,&vao);glBindVertexArray(vao);program=makeProgram();glUseProgram(program);
  glViewport(3,5,27,31);glScissor(2,4,5,7);glEnable(GL_SCISSOR_TEST);
  glEnable(GL_STENCIL_TEST);glEnable(GL_COLOR_LOGIC_OP);glEnable(GL_FRAMEBUFFER_SRGB);
  glEnable(GL_SAMPLE_ALPHA_TO_COVERAGE);glEnable(GL_CLIP_DISTANCE0);
  return good&&program!=0&&glGetError()==GL_NO_ERROR;
 }
 bool unchanged()const{
  bool good=true;GLint v=0,viewport[4]{},scissor[4]{};
  glGetIntegerv(GL_READ_FRAMEBUFFER_BINDING,&v);good &= require(v==static_cast<GLint>(readFbo),"read FBO was not restored");
  glGetIntegerv(GL_DRAW_FRAMEBUFFER_BINDING,&v);good &= require(v==static_cast<GLint>(drawFbo),"draw FBO was not restored");
  glGetIntegerv(GL_READ_BUFFER,&v);good &= require(v==GL_COLOR_ATTACHMENT0,"custom read buffer changed");
  glGetIntegerv(GL_DRAW_BUFFER0,&v);good &= require(v==GL_COLOR_ATTACHMENT0,"custom draw buffer changed");
  glBindFramebuffer(GL_READ_FRAMEBUFFER,0);glGetIntegerv(GL_READ_BUFFER,&v);
  good &= require(v==GL_FRONT,"default read buffer was not restored");glBindFramebuffer(GL_READ_FRAMEBUFFER,readFbo);
  glGetIntegerv(GL_CURRENT_PROGRAM,&v);good &= require(v==static_cast<GLint>(program),"program was not restored");
  glGetIntegerv(GL_VERTEX_ARRAY_BINDING,&v);good &= require(v==static_cast<GLint>(vao),"VAO was not restored");
  glGetIntegerv(GL_ACTIVE_TEXTURE,&v);good &= require(v==GL_TEXTURE3,"active texture unit changed");
  glGetIntegerv(GL_TEXTURE_BINDING_2D,&v);good &= require(v==static_cast<GLint>(unit3),"unit 3 texture changed");
  glActiveTexture(GL_TEXTURE0);glGetIntegerv(GL_TEXTURE_BINDING_2D,&v);good &= require(v==static_cast<GLint>(unit0),"unit 0 texture changed");
  if(hasSampler){glGetIntegerv(GL_SAMPLER_BINDING,&v);good &= require(v==static_cast<GLint>(sampler),"unit 0 sampler changed");}
  glActiveTexture(GL_TEXTURE3);
  glGetIntegerv(GL_VIEWPORT,viewport);glGetIntegerv(GL_SCISSOR_BOX,scissor);
  good &= require(viewport[0]==3&&viewport[1]==5&&viewport[2]==27&&viewport[3]==31,"viewport changed");
  good &= require(scissor[0]==2&&scissor[1]==4&&scissor[2]==5&&scissor[3]==7,"scissor box changed");
  for(GLenum cap:{GL_SCISSOR_TEST,GL_STENCIL_TEST,GL_COLOR_LOGIC_OP,GL_FRAMEBUFFER_SRGB,GL_SAMPLE_ALPHA_TO_COVERAGE,GL_CLIP_DISTANCE0})
   good &= require(glIsEnabled(cap),"caller enabled capability changed");
  good &= require(glGetError()==GL_NO_ERROR,"unexpected GL error after state check");
  return good;
 }
 void release(){
  glUseProgram(0);glBindVertexArray(0);glBindFramebuffer(GL_FRAMEBUFFER,0);
  glActiveTexture(GL_TEXTURE0);if(hasSampler)glBindSampler(0,0);
  if(sampler)glDeleteSamplers(1,&sampler);
  glDeleteProgram(program);glDeleteVertexArrays(1,&vao);
  const GLuint tex[]={readTex,drawTex,unit0,unit3};glDeleteTextures(4,tex);
  const GLuint fbo[]={readFbo,drawFbo};glDeleteFramebuffers(2,fbo);
 }
};

static std::vector<unsigned char> pixels(GLuint texture,int w,int h){
 if(!texture)return {};
 GLint saved=0,bw=0,bh=0;glGetIntegerv(GL_TEXTURE_BINDING_2D,&saved);
 glBindTexture(GL_TEXTURE_2D,texture);glGetTexLevelParameteriv(GL_TEXTURE_2D,0,GL_TEXTURE_WIDTH,&bw);
 glGetTexLevelParameteriv(GL_TEXTURE_2D,0,GL_TEXTURE_HEIGHT,&bh);
 std::vector<unsigned char> rgba;
 if(bw==w&&bh==h){rgba.resize(static_cast<size_t>(w)*h*4);glGetTexImage(GL_TEXTURE_2D,0,GL_RGBA,GL_UNSIGNED_BYTE,rgba.data());}
 glBindTexture(GL_TEXTURE_2D,saved);return rgba;
}

static bool fixture(int requestedSamples){
 glfwDefaultWindowHints();glfwWindowHint(GLFW_VISIBLE,GLFW_FALSE);
 glfwWindowHint(GLFW_CONTEXT_VERSION_MAJOR,3);glfwWindowHint(GLFW_CONTEXT_VERSION_MINOR,2);
 glfwWindowHint(GLFW_OPENGL_PROFILE,GLFW_OPENGL_CORE_PROFILE);glfwWindowHint(GLFW_ALPHA_BITS,0);
 glfwWindowHint(GLFW_SAMPLES,requestedSamples);
 GLFWwindow* window=glfwCreateWindow(160,120,"acrylic regression",nullptr,nullptr);
 if(!window){if(requestedSamples){std::printf("SKIP MSAA context unavailable\n");return true;}return require(false,"core context unavailable");}
 glfwMakeContextCurrent(window);
 GLint samples=0,alpha=0;glGetIntegerv(GL_SAMPLES,&samples);
 glGetFramebufferAttachmentParameteriv(GL_FRAMEBUFFER,GL_BACK_LEFT,GL_FRAMEBUFFER_ATTACHMENT_ALPHA_SIZE,&alpha);
 if(requestedSamples>0&&samples<requestedSamples){std::printf("SKIP requested MSAA %d actual %d\n",requestedSamples,samples);glfwDestroyWindow(window);return true;}
 if(alpha!=0)std::printf("NOTE alpha-less framebuffer not available (actual alpha bits %d)\n",alpha);
 int w=0,h=0;glfwGetFramebufferSize(window,&w,&h);
 bool good=require(w>=160&&h>=120,"framebuffer too small");
 glDrawBuffer(GL_BACK);glReadBuffer(GL_BACK);glViewport(0,0,w,h);glDisable(GL_FRAMEBUFFER_SRGB);glEnable(GL_SCISSOR_TEST);
 // A broad color edge should retain each side, yet mix smoothly at its center.
 glScissor(0,0,w/2,h);glClearColor(1,0,0,0);glClear(GL_COLOR_BUFFER_BIT);
 glScissor(w/2,0,w-w/2,h);glClearColor(0,0,1,0);glClear(GL_COLOR_BUFFER_BIT);glDisable(GL_SCISSOR_TEST);
 Caller caller;good &= require(caller.setup(),"could not establish caller state");
 Backdrop backdrop;const int x=(w-128)/2,y=(h-96)/2;
 const GLuint result=backdrop.capture(x,y,128,96,48.f);
 good &= require(result!=0,"step capture failed");good &= caller.unchanged();
 const auto image=pixels(result,64,48);
 good &= require(!image.empty(),"first capture dimensions wrong");
 if(!image.empty()){
  const auto pixel=[&](int px){return &image[(24*64+px)*4];};
  const auto* left=pixel(2);const auto* middle=pixel(31);const auto* right=pixel(61);
  bool opaque=true;for(size_t i=3;i<image.size();i+=4)opaque=opaque&&image[i]==255;
  good &= require(opaque,"result alpha is not opaque");
  good &= require(left[0]>220&&left[2]<35&&right[0]<35&&right[2]>220,"blur smeared or lost broad color regions");
  good &= require(middle[0]>70&&middle[0]<185&&middle[2]>70&&middle[2]<185,"edge did not mix smoothly");
 }
 const GLuint resized=backdrop.capture(x+9,y+7,94,62,24.f);
 good &= require(resized!=0&&!pixels(resized,47,31).empty(),"resized capture dimensions wrong");good &= caller.unchanged();
 const GLuint repeat=backdrop.capture(x+9,y+7,94,62,24.f);
 good &= require(repeat==resized,"same-size capture did not reuse texture");good &= caller.unchanged();
 for(float invalid:{0.f,-1.f,std::numeric_limits<float>::quiet_NaN()}){
  good &= require(backdrop.capture(x,y,8,8,invalid)==0,"invalid radius did not fall back");good &= caller.unchanged();
 }
 good &= require(backdrop.capture(x,y,0,8,24.f)==0&&backdrop.capture(x,y,8,0,24.f)==0,"empty crop did not fall back");good &= caller.unchanged();
 std::printf("samples=%d alphaBits=%d resize=%s state=%s\n",samples,alpha,resized?"ok":"failed",good?"ok":"failed");
 backdrop.release();caller.release();glfwDestroyWindow(window);return good;
}
int main(){
 if(!glfwInit()){std::fprintf(stderr,"GLFW initialization failed\n");return 2;}
 const bool single=fixture(0),multisampled=fixture(4);glfwTerminate();return single&&multisampled?0:1;
}