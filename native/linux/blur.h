// OpenGL core-profile version of the Windows separable Gaussian backdrop.
// Blur at half resolution to keep the bounded kernel inexpensive; resolve
// multisampling before scaling, and treat the game scene as opaque RGB.
class Backdrop {
 struct Target {
  GLuint tex=0,fbo=0; int w=0,h=0;GLenum format=0;
  bool resize(int width,int height,GLenum internalFormat=GL_RGBA8) {
   if(w==width&&h==height&&tex&&fbo&&format==internalFormat)return true;
   w=h=0;
   if(!tex)glGenTextures(1,&tex);
   if(!fbo)glGenFramebuffers(1,&fbo);
   if(!tex||!fbo)return false;
   glBindTexture(GL_TEXTURE_2D,tex);
   glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MIN_FILTER,GL_LINEAR);
   glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MAG_FILTER,GL_LINEAR);
   glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_S,GL_CLAMP_TO_EDGE);
   glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_T,GL_CLAMP_TO_EDGE);
   glTexImage2D(GL_TEXTURE_2D,0,internalFormat,width,height,0,GL_RGBA,GL_UNSIGNED_BYTE,nullptr);
   glBindFramebuffer(GL_DRAW_FRAMEBUFFER,fbo);
   glFramebufferTexture2D(GL_DRAW_FRAMEBUFFER,GL_COLOR_ATTACHMENT0,GL_TEXTURE_2D,tex,0);
   glDrawBuffer(GL_COLOR_ATTACHMENT0);
   if(glCheckFramebufferStatus(GL_DRAW_FRAMEBUFFER)!=GL_FRAMEBUFFER_COMPLETE)return false;
   w=width;h=height;format=internalFormat;return true;
  }
  void release(){glDeleteTextures(1,&tex);glDeleteFramebuffers(1,&fbo);*this={};}
 };
 struct State {
  GLint read=0,draw=0,backRead=0,unit=0,texture=0,sampler=0,program=0,vao=0,unpack=0,viewport[4]{},polygon[2]{};
  GLboolean colorMask[4]{},blend=GL_FALSE,doubleBuffer=GL_TRUE;
  bool samplerSupported=false;
  static constexpr std::array<GLenum,8> caps={GL_SCISSOR_TEST,GL_DEPTH_TEST,GL_STENCIL_TEST,GL_CULL_FACE,
     GL_RASTERIZER_DISCARD,GL_COLOR_LOGIC_OP,GL_FRAMEBUFFER_SRGB,GL_SAMPLE_ALPHA_TO_COVERAGE};
  std::array<GLboolean,caps.size()> flags{};
  std::array<GLboolean,8> clips{};
  GLint clipCount=0;
  State(){
   glGetIntegerv(GL_READ_FRAMEBUFFER_BINDING,&read);glGetIntegerv(GL_DRAW_FRAMEBUFFER_BINDING,&draw);
   glGetIntegerv(GL_ACTIVE_TEXTURE,&unit);glActiveTexture(GL_TEXTURE0);
   glGetIntegerv(GL_TEXTURE_BINDING_2D,&texture);
   glGetIntegerv(GL_PIXEL_UNPACK_BUFFER_BINDING,&unpack);glBindBuffer(GL_PIXEL_UNPACK_BUFFER,0);
   samplerSupported=epoxy_gl_version()>=33||epoxy_has_gl_extension("GL_ARB_sampler_objects");
   if(samplerSupported){glGetIntegerv(GL_SAMPLER_BINDING,&sampler);glBindSampler(0,0);}
   glGetIntegerv(GL_CURRENT_PROGRAM,&program);glGetIntegerv(GL_VERTEX_ARRAY_BINDING,&vao);
   glGetIntegerv(GL_VIEWPORT,viewport);glGetIntegerv(GL_POLYGON_MODE,polygon);
   glGetBooleani_v(GL_COLOR_WRITEMASK,0,colorMask);glColorMaski(0,GL_TRUE,GL_TRUE,GL_TRUE,GL_TRUE);
   blend=glIsEnabledi(GL_BLEND,0);glDisablei(GL_BLEND,0);
   for(size_t i=0;i<caps.size();++i){flags[i]=glIsEnabled(caps[i]);glDisable(caps[i]);}
   glGetIntegerv(GL_MAX_CLIP_DISTANCES,&clipCount);
   clipCount=std::clamp(clipCount,0,static_cast<int>(clips.size()));
   for(int i=0;i<clipCount;++i){clips[i]=glIsEnabled(GL_CLIP_DISTANCE0+i);glDisable(GL_CLIP_DISTANCE0+i);}
   glPolygonMode(GL_FRONT_AND_BACK,GL_FILL);
   glBindFramebuffer(GL_READ_FRAMEBUFFER,0);glGetIntegerv(GL_READ_BUFFER,&backRead);
   glBindFramebuffer(GL_DRAW_FRAMEBUFFER,0);glGetBooleanv(GL_DOUBLEBUFFER,&doubleBuffer);
   glReadBuffer(doubleBuffer?GL_BACK:GL_FRONT);
  }
  ~State(){
   glBindFramebuffer(GL_READ_FRAMEBUFFER,0);glReadBuffer(backRead);
   glBindFramebuffer(GL_READ_FRAMEBUFFER,read);glBindFramebuffer(GL_DRAW_FRAMEBUFFER,draw);
   glUseProgram(program);glBindVertexArray(vao);glBindBuffer(GL_PIXEL_UNPACK_BUFFER,unpack);
   glViewport(viewport[0],viewport[1],viewport[2],viewport[3]);
   glPolygonMode(GL_FRONT_AND_BACK,polygon[0]);
   glColorMaski(0,colorMask[0],colorMask[1],colorMask[2],colorMask[3]);
   if(blend)glEnablei(GL_BLEND,0);else glDisablei(GL_BLEND,0);
   for(size_t i=0;i<caps.size();++i){if(flags[i])glEnable(caps[i]);else glDisable(caps[i]);}
   for(int i=0;i<clipCount;++i){if(clips[i])glEnable(GL_CLIP_DISTANCE0+i);else glDisable(GL_CLIP_DISTANCE0+i);}
   glActiveTexture(GL_TEXTURE0);glBindTexture(GL_TEXTURE_2D,texture);
   if(samplerSupported)glBindSampler(0,sampler);
   glActiveTexture(unit);
  }
 };
 // Older core-profile drivers require matching color formats for an MSAA resolve.
 // Unusual default buffers fall back to the translucent tint rather than risking an invalid blit.
 static GLenum resolveFormat(GLenum attachment){
  GLint r=0,g=0,b=0,a=0,encoding=0,type=0;
  glGetFramebufferAttachmentParameteriv(GL_READ_FRAMEBUFFER,attachment,GL_FRAMEBUFFER_ATTACHMENT_RED_SIZE,&r);
  glGetFramebufferAttachmentParameteriv(GL_READ_FRAMEBUFFER,attachment,GL_FRAMEBUFFER_ATTACHMENT_GREEN_SIZE,&g);
  glGetFramebufferAttachmentParameteriv(GL_READ_FRAMEBUFFER,attachment,GL_FRAMEBUFFER_ATTACHMENT_BLUE_SIZE,&b);
  glGetFramebufferAttachmentParameteriv(GL_READ_FRAMEBUFFER,attachment,GL_FRAMEBUFFER_ATTACHMENT_ALPHA_SIZE,&a);
  glGetFramebufferAttachmentParameteriv(GL_READ_FRAMEBUFFER,attachment,GL_FRAMEBUFFER_ATTACHMENT_COLOR_ENCODING,&encoding);
  glGetFramebufferAttachmentParameteriv(GL_READ_FRAMEBUFFER,attachment,GL_FRAMEBUFFER_ATTACHMENT_COMPONENT_TYPE,&type);
  if(type!=GL_UNSIGNED_NORMALIZED)return 0;
  if(r==8&&g==8&&b==8&&(a==0||a==8)){
   if(encoding==GL_SRGB)return a?GL_SRGB8_ALPHA8:GL_SRGB8;
   if(encoding==GL_LINEAR)return a?GL_RGBA8:GL_RGB8;
  }
  if(encoding==GL_LINEAR&&r==10&&g==10&&b==10&&a==2)return GL_RGB10_A2;
  return 0;
 }
 static constexpr int maxTaps=19; // radius 72 at half resolution -> 36 px
 Target resolved,blur[2];
 GLuint program=0,vao=0;
 GLint direction=-1,kernel=-1,tapCount=-1;
 float lastRadius=-1;
 bool initialized=false;
 static GLuint compile(GLenum type,const char* source){
  GLuint shader=glCreateShader(type);if(!shader)return 0;
  glShaderSource(shader,1,&source,nullptr);glCompileShader(shader);
  GLint good=0;glGetShaderiv(shader,GL_COMPILE_STATUS,&good);
  if(!good){glDeleteShader(shader);return 0;}return shader;
 }
 bool initialize(){
  const char* vertex=R"GLSL(#version 150
out vec2 uv;
void main(){
 uv=vec2((gl_VertexID<<1)&2,gl_VertexID&2);
 gl_Position=vec4(uv*2.0-1.0,0.0,1.0);
}
)GLSL";
  const char* fragment=R"GLSL(#version 150
uniform sampler2D scene;
uniform vec2 direction;
uniform int tapCount;
uniform vec2 kernel[19];
in vec2 uv;
out vec4 result;
void main(){
 vec3 color=texture(scene,uv).rgb*kernel[0].y;
 for(int i=1;i<tapCount;++i){
  vec2 offset=direction*kernel[i].x;
  color+=kernel[i].y*(texture(scene,uv+offset).rgb+texture(scene,uv-offset).rgb);
 }
 result=vec4(color,1.0);
}
)GLSL";
  GLuint vs=compile(GL_VERTEX_SHADER,vertex),fs=compile(GL_FRAGMENT_SHADER,fragment);
  if(vs&&fs){
   program=glCreateProgram();
   if(program){
    glAttachShader(program,vs);glAttachShader(program,fs);glLinkProgram(program);
    GLint good=0;glGetProgramiv(program,GL_LINK_STATUS,&good);
    if(!good){glDeleteProgram(program);program=0;}
   }
  }
  if(vs)glDeleteShader(vs);if(fs)glDeleteShader(fs);
  if(!program)return false;
  glGenVertexArrays(1,&vao);
  const GLint scene=glGetUniformLocation(program,"scene");
  direction=glGetUniformLocation(program,"direction");kernel=glGetUniformLocation(program,"kernel[0]");
  tapCount=glGetUniformLocation(program,"tapCount");
  if(!vao||scene<0||direction<0||kernel<0||tapCount<0){
   glDeleteVertexArrays(1,&vao);glDeleteProgram(program);vao=program=0;return false;
  }
  glUseProgram(program);glUniform1i(scene,0);
  return true;
 }
 void setKernel(float radius){
  if(lastRadius==radius)return;
  lastRadius=radius;
  const float sigma=std::max(radius/3.f,.25f);
  const int extent=static_cast<int>(std::ceil(radius));
  const auto weight=[&](int p){const float n=p/sigma;return std::exp(-.5f*n*n);};
  std::array<float,maxTaps*2> samples{};
  samples[1]=1.f;int count=1;float total=1.f;
  for(int p=1;p<=extent&&count<maxTaps;p+=2){
   const float first=weight(p),second=p<extent?weight(p+1):0.f,sum=first+second;
   if(sum<.000001f)break;
   samples[count*2]=p+second/sum;samples[count*2+1]=sum;total+=2*sum;++count;
  }
  for(int i=0;i<count;++i)samples[i*2+1]/=total;
  glUniform1i(tapCount,count);glUniform2fv(kernel,count,samples.data());
 }
 void pass(const Target& source,const Target& destination,float dx,float dy){
  glBindFramebuffer(GL_DRAW_FRAMEBUFFER,destination.fbo);
  glBindTexture(GL_TEXTURE_2D,source.tex);
  glUniform2f(direction,dx,dy);
  glDrawArrays(GL_TRIANGLES,0,3);
 }
public:
 GLuint capture(int x,int y,int w,int h,float radius){
  if(w<=0||h<=0||!std::isfinite(radius)||radius<=0)return 0;
  State restore;
  if(!initialized){initialized=true;if(!initialize())return 0;}
  if(!program)return 0;
  GLint samples=0,maxTexture=0;glGetIntegerv(GL_SAMPLES,&samples);glGetIntegerv(GL_MAX_TEXTURE_SIZE,&maxTexture);
  if(glCheckFramebufferStatus(GL_READ_FRAMEBUFFER)!=GL_FRAMEBUFFER_COMPLETE)return 0;
  const int a=std::max(1,w/2),b=std::max(1,h/2);
  if(a>maxTexture||b>maxTexture||(samples>0&&(w>maxTexture||h>maxTexture)))return 0;
  if(!blur[0].resize(a,b)||!blur[1].resize(a,b))return 0;
  if(samples>0){
   // OpenGL cannot resolve multisampling and scale the framebuffer together.
   const GLenum format=resolveFormat(restore.doubleBuffer?GL_BACK_LEFT:GL_FRONT_LEFT);
   if(!format||!resolved.resize(w,h,format))return 0;
   glBindFramebuffer(GL_READ_FRAMEBUFFER,0);
   glBindFramebuffer(GL_DRAW_FRAMEBUFFER,resolved.fbo);
   glBlitFramebuffer(x,y,x+w,y+h,0,0,w,h,GL_COLOR_BUFFER_BIT,GL_NEAREST);
   glBindFramebuffer(GL_READ_FRAMEBUFFER,resolved.fbo);glReadBuffer(GL_COLOR_ATTACHMENT0);
   x=y=0;
  }else glBindFramebuffer(GL_READ_FRAMEBUFFER,0);
  glBindFramebuffer(GL_DRAW_FRAMEBUFFER,blur[0].fbo);
  glBlitFramebuffer(x,y,x+w,y+h,0,0,a,b,GL_COLOR_BUFFER_BIT,GL_LINEAR);
  glViewport(0,0,a,b);glUseProgram(program);glBindVertexArray(vao);
  setKernel(std::clamp(radius*.5f,.5f,36.f));
  pass(blur[0],blur[1],1.f/a,0.f);
  pass(blur[1],blur[0],0.f,1.f/b);
  return blur[0].tex;
 }
 void release(){
  resolved.release();for(auto& target:blur)target.release();
  if(vao)glDeleteVertexArrays(1,&vao);if(program)glDeleteProgram(program);
  *this={};
 }
};
