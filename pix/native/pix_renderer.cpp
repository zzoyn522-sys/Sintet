#define WIN32_LEAN_AND_MEAN
#define NOMINMAX
#include <windows.h>
#include <gl/GL.h>
#include <wincodec.h>
#include <wrl/client.h>
#include <algorithm>
#include <array>
#include <cmath>
#include <cstring>
#include <stdexcept>
#include <vector>
#include "pix_renderer.h"
#include "pix_animation.h"

namespace SintetPix {
namespace {
constexpr float pi = 3.14159265359f;
constexpr std::size_t maxContacts=10;
constexpr Vec worldUp{0,1,0};
const Vec camera = Vec{-4.2f,10.5f-7.02f,34}.unit();
const Vec cameraRight = worldUp.cross(camera).unit();
const Vec cameraUp = camera.cross(cameraRight);
Vec viewDirection(Vec v) { return {v.dot(cameraRight),v.dot(cameraUp),v.dot(camera)}; }
struct Node {
 int parent;
 Vec position, rotation, scale;
 unsigned texture, material;
 Vec contact;
 float contactRadius;
 std::vector<int> children;
 std::vector<float> vertices, normals, uv;
 std::vector<GLuint> indices;
};
struct Asset { std::vector<Node> nodes; std::vector<Clip> clips; std::vector<unsigned> contacts; };

HMODULE module() {
 HMODULE result=nullptr;
 GetModuleHandleExW(GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS|GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT,
  reinterpret_cast<LPCWSTR>(&module),&result);
 return result;
}

struct Resource {
 const BYTE* data=nullptr;
 size_t size=0;
 explicit Resource(int id) {
  const auto owner=module();
  const auto info=FindResourceW(owner,MAKEINTRESOURCEW(id),RT_RCDATA);
  if (info) {
   data=static_cast<const BYTE*>(LockResource(LoadResource(owner,info)));
   size=SizeofResource(owner,info);
  }
 }
};
class Reader {
 Resource resource{501};
 size_t offset=0;
public:
 template<class T> void read(T* destination,size_t count) {
  if (!resource.data || count>(resource.size-offset)/sizeof(T)) throw std::runtime_error("Invalid PIX asset");
  if (count) std::memcpy(destination,resource.data+offset,count*sizeof(T));
  offset+=count*sizeof(T);
 }
 template<class T> T value() { T result{}; read(&result,1); return result; }
 template<class T> void read(std::vector<T>& destination,size_t count) {
  if (count>(resource.size-offset)/sizeof(T)) throw std::runtime_error("Invalid PIX asset array");
  destination.resize(count);
  read(destination.data(),count);
 }
};
Asset readAsset() {
 Reader reader;
 if (reader.value<unsigned>()!=0x33584950) throw std::runtime_error("Invalid PIX header");
 Asset asset;
 asset.nodes.resize(reader.value<unsigned>());
 for (size_t i=0;i<asset.nodes.size();++i) {
  auto& node=asset.nodes[i];
  node.parent=reader.value<int>();
  if (node.parent < -1 || node.parent>=static_cast<int>(i)) throw std::runtime_error("Invalid PIX parent");
  if (node.parent>=0) asset.nodes[node.parent].children.push_back(static_cast<int>(i));
  node.position=reader.value<Vec>();
  node.rotation=reader.value<Vec>();
  node.scale=reader.value<Vec>();
  node.texture=reader.value<unsigned>();
  node.material=reader.value<unsigned>();
  node.contact=reader.value<Vec>();
  node.contactRadius=reader.value<float>();
  if (node.texture>2 || node.material>8 || !std::isfinite(node.contactRadius) || node.contactRadius<0)
   throw std::runtime_error("Invalid PIX material");
  if (node.contactRadius>0 && asset.contacts.size()<maxContacts) asset.contacts.push_back(static_cast<unsigned>(i));
  const auto vertices=reader.value<unsigned>();
  const auto indices=reader.value<unsigned>();
  reader.read(node.vertices,size_t(vertices)*3);
  reader.read(node.normals,size_t(vertices)*3);
  reader.read(node.uv,size_t(vertices)*2);
  reader.read(node.indices,indices);
 }
 asset.clips.resize(reader.value<unsigned>());
 if (asset.clips.size()<2) throw std::runtime_error("Missing PIX clips");
 for (auto& clip:asset.clips) {
  std::vector<char> name;
  const unsigned nameLength=reader.value<unsigned>();
  if (!nameLength || nameLength>128) throw std::runtime_error("Invalid PIX clip name");
  reader.read(name,nameLength);
  clip.name.assign(name.begin(),name.end());
  clip.mode=reader.value<unsigned>();
  clip.duration=reader.value<float>();
  if (!std::isfinite(clip.duration) || clip.duration<=0 || clip.mode>2)
   throw std::runtime_error("Invalid PIX duration");
  clip.tracks.resize(reader.value<unsigned>());
  for (auto& track:clip.tracks) {
   track.node=reader.value<unsigned>();
   track.channel=reader.value<unsigned>();
   reader.read(track.keys,reader.value<unsigned>());
   if (track.node>=asset.nodes.size() || track.channel>=3 || track.keys.empty())
    throw std::runtime_error("Invalid PIX animation");
  }
 }
 if (asset.clips.front().name!="Idle" || asset.clips.front().mode!=1) throw std::runtime_error("Missing PIX Idle");
 return asset;
}

struct Panel { Vec position, color; float size, intensity; };
constexpr Panel panels[]={
 {{-10,16,13},{1,.95f,.89f},11.52f,8.f},
 {{10,8,9},{.88f,.92f,1},11.52f,3.125f},
 {{2,17,-6},{.98f,.95f,1},10.63f,4.f}
};
std::vector<float> studioLighting() {
 struct Sample { Vec direction, half, color; float weight; };
 std::vector<Sample> samples;
 for (const auto& panel:panels) {
  const Vec center=panel.position-Vec{0,6,0}, facing=center.unit();
  const Vec right=worldUp.cross(facing).unit(), up=facing.cross(right);
  const float sampleArea=panel.size*panel.size/25;
  for (int row=0;row<5;++row) for (int column=0;column<5;++column) {
   const Vec point=center+right*(panel.size*((column+.5f)/5-.5f))+up*(panel.size*((row+.5f)/5-.5f));
   const Vec direction=point.unit();
   const Vec view=viewDirection(direction);
   const float weight=.62f*panel.intensity*sampleArea*facing.dot(direction)/(pi*point.dot(point));
   samples.push_back({view,(view+Vec{0,0,1}).unit(),panel.color,weight});
  }
 }
 const Vec up=viewDirection(worldUp);
 const Vec crown=(viewDirection((Vec{-4,17,4.5f}-Vec{0,6,0}).unit())+Vec{0,0,1}).unit();
 std::vector<float> pixels;
 pixels.reserve(128*64*4);
 for (int row=0;row<64;++row) {
  const float latitude=((row+.5f)/64-.5f)*pi, horizontal=std::cos(latitude);
  for (int column=0;column<128;++column) {
   const float longitude=((column+.5f)/128-.5f)*2*pi;
   const Vec normal{horizontal*std::cos(longitude),std::sin(latitude),horizontal*std::sin(longitude)};
   const float ambient=.482f*(2.08f+.35f*std::max(0.f,-normal.dot(up)));
   Vec color=Vec{.2736f,.2784f,.2976f}*ambient;
   float gloss=0;
   for (const auto& light:samples) {
    const float diffuse=normal.dot(light.direction);
    if (diffuse<=0) continue;
    color=color+light.color*(diffuse*light.weight);
    gloss+=.18f*light.weight*std::pow(std::max(0.f,normal.dot(light.half)),16.f);
   }
   gloss+=.10f*std::pow(std::max(0.f,normal.dot(crown)),22.f)*ease((normal.dot(up)-.10f)/.42f);
   pixels.insert(pixels.end(),{color.x,color.y,color.z,gloss});
  }
 }
 return pixels;
}

bool loadAtlas(GLuint texture,int resourceId) {
 using Microsoft::WRL::ComPtr;
 const Resource atlas(resourceId);
 if (!atlas.data) return false;
 ComPtr<IWICImagingFactory> factory;
 ComPtr<IWICStream> stream;
 ComPtr<IWICBitmapDecoder> decoder;
 ComPtr<IWICBitmapFrameDecode> frame;
 ComPtr<IWICFormatConverter> converter;
 UINT width=0,height=0;
 if (FAILED(CoCreateInstance(CLSID_WICImagingFactory,nullptr,CLSCTX_INPROC_SERVER,IID_PPV_ARGS(&factory))) ||
     FAILED(factory->CreateStream(&stream)) ||
     FAILED(stream->InitializeFromMemory(const_cast<BYTE*>(atlas.data),static_cast<DWORD>(atlas.size))) ||
     FAILED(factory->CreateDecoderFromStream(stream.Get(),nullptr,WICDecodeMetadataCacheOnLoad,&decoder)) ||
     FAILED(decoder->GetFrame(0,&frame)) ||
     FAILED(frame->GetSize(&width,&height)) || !width || !height ||
     FAILED(factory->CreateFormatConverter(&converter)) ||
     FAILED(converter->Initialize(frame.Get(),GUID_WICPixelFormat32bppRGBA,WICBitmapDitherTypeNone,nullptr,0,WICBitmapPaletteTypeCustom))) return false;
 std::vector<BYTE> rgba(size_t(width)*height*4);
 if (FAILED(converter->CopyPixels(nullptr,width*4,static_cast<UINT>(rgba.size()),rgba.data()))) return false;
 for (UINT y=0;y<height/2;++y) {
  auto first=rgba.begin()+size_t(y)*width*4;
  std::swap_ranges(first,first+width*4,rgba.begin()+size_t(height-1-y)*width*4);
 }
 glBindTexture(GL_TEXTURE_2D,texture);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MIN_FILTER,GL_LINEAR_MIPMAP_LINEAR);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MAG_FILTER,GL_LINEAR);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_S,0x812F);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_T,0x812F);
 glTexImage2D(GL_TEXTURE_2D,0,0x8C43,width,height,0,GL_RGBA,GL_UNSIGNED_BYTE,rgba.data());
 const auto mipmap=reinterpret_cast<void(APIENTRY*)(GLenum)>(wglGetProcAddress("glGenerateMipmap"));
 if (mipmap) mipmap(GL_TEXTURE_2D);
 else glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MIN_FILTER,GL_LINEAR);
 return true;
}

constexpr char vertexShader[]=R"GLSL(#version 120
varying vec3 studioNormal;
varying vec3 studioPoint;
varying vec3 meshNormal;
varying vec3 meshPoint;
void main() {
 studioNormal=gl_NormalMatrix*gl_Normal;
 meshNormal=gl_Normal;
 meshPoint=gl_Vertex.xyz;
 studioPoint=(gl_ModelViewMatrix*gl_Vertex).xyz;
 gl_TexCoord[0]=gl_MultiTexCoord0;
 gl_Position=ftransform();
}
)GLSL";
// Preset exposure and AgX transform used by the previous PIX scene.
constexpr char fragmentShader[]=R"GLSL(#version 120
uniform sampler2D atlas;
uniform int straightAlpha;
uniform sampler2D studio;
uniform int pixMaterial;
uniform vec4 pixContact[10];
uniform vec4 pixBowKnot;
varying vec3 studioNormal;
varying vec3 studioPoint;
varying vec3 meshNormal;
varying vec3 meshPoint;
float contactAO(vec3 point,vec3 normal) {
 float result=0.0;
 for (int i=0;i<10;++i) {
  vec4 emitter=pixContact[i];
  if (emitter.w<.015) continue;
  vec3 delta=emitter.xyz-point;
  float square=max(dot(delta,delta),.0001), radius2=emitter.w*emitter.w;
  float facing=clamp((dot(normal,delta)*inversesqrt(square)+.15)/1.15,0.0,1.0);
  float solid=radius2/(radius2+square);
  result+=.93*facing*solid*sqrt(solid);
 }
 return clamp(1.0-result,.56,1.0);
}
float pixelBodyLight(vec3 n,vec3 point) {
 float diffuse=smoothstep(-.12,.90,dot(n,normalize(vec3(-.48,.66,.57))));
 float edge=pow(1.0-clamp(n.z,0.0,1.0),3.0);
 float up=smoothstep(-.75,.10,n.y);
 return mix(.78,1.075,diffuse)*(1.0-.18*edge*(1.0-up))*contactAO(point,n);
}
float pixelVelvet(vec3 n) {
 float edge=pow(1.0-clamp(n.z,0.0,1.0),3.0);
 return edge*smoothstep(-.20,.75,n.y)*.044;
}
float bowLight(vec3 n,vec3 point,bool knot) {
 float key=smoothstep(-.24,.90,dot(n,normalize(vec3(-.52,.75,.42))));
 float crease=0.0;
 if (!knot && pixBowKnot.w>.015) {
  vec3 d=pixBowKnot.xyz-point;
  float span=pixBowKnot.w*.83;
  crease=exp2(-2.8*dot(d,d)/max(span*span,.001));
 }
 return mix(.55,1.16,key)*(1.0-.33*crease);
}
float bowSatin(vec3 n,bool knot) {
 float sheen=pow(max(0.0,dot(n,normalize(vec3(-.38,.73,.56)))),16.0);
 return (knot?.058:.085)*sheen;
}
float headphoneDepth(vec3 n,bool foam) {
 float key=smoothstep(-.46,.82,dot(n,normalize(vec3(-.42,.73,.54))));
 float contour=pow(1.0-clamp(n.z,0.0,1.0),2.0)*(1.0-smoothstep(-.6,.45,n.y));
 return mix(foam?.53:.62,foam?.99:1.13,key)*(1.0-(foam?.28:.18)*contour);
}
float cupSatin(vec3 n) {
 return .067*pow(max(0.0,dot(n,normalize(vec3(-.35,.55,.75)))),19.0);
}
float crownReflection(vec3 n,vec3 point) {
 // A broad reflection of the studio strip on the upper right porcelain lobe.
 float along=(point.x-2.30)/1.04;
 float across=(point.y-4.85-.11*(point.x-2.30))/.23;
 float shape=exp2(-1.55*(along*along+across*across));
 float surface=smoothstep(-.05,1.02,point.z)*(1.0-smoothstep(2.30,3.2,point.z));
 float specular=.64+.36*pow(max(0.0,dot(n,normalize(vec3(.22,.93,.29)))),9.0);
 return .58*shape*surface*specular*smoothstep(-.18,.16,n.z);
}
float headbandReflection(vec3 n,vec3 localNormal,vec3 localPoint,bool piping) {
 // The outer edge catches a grazing softbox; keep it off the purple front face.
 vec2 outward=normalize(localPoint.xy);
 float edge=smoothstep(.53,.93,dot(normalize(localNormal).xy,outward));
 float crest=smoothstep(1.85,4.70,localPoint.y);
 float fresnel=pow(1.0-clamp(n.z,0.0,1.0),1.55)*smoothstep(-.23,.072,n.z);
 float largeBox=pow(max(0.0,dot(n,normalize(vec3(-.20,.88,.43)))),12.0);
 return edge*crest*(.68*fresnel+.16*largeBox)*(piping?1.0:.67);
}
float eyeSoftbox(vec3 n,float luma) {
 float top=pow(max(0.0,n.y),24.0);
 float key=pow(max(0.0,dot(n,normalize(vec3(-.28,.48,.83)))),36.0);
 return (1.0-smoothstep(.065,.105,luma))*(.125*top+.105*key);
}
vec3 agx(vec3 color) {
 const mat3 toRec2020=mat3(.6274,.0691,.0164,.3293,.9195,.0880,.0433,.0113,.8956);
 const mat3 toSRGB=mat3(1.6605,-.1246,-.0182,-.5876,1.1329,-.1006,-.0728,-.0083,1.1187);
 const mat3 inset=mat3(.856627,.137319,.111898,.095121,.761242,.076799,.048252,.101439,.811302);
 const mat3 outset=mat3(1.127101,-.141330,-.141330,-.110607,1.157824,-.110607,-.016494,-.016494,1.251936);
 vec3 x=clamp((log2(max(inset*toRec2020*(color*1.20),vec3(1e-10)))+12.47393)/16.5,0.0,1.0);
 vec3 x2=x*x, x4=x2*x2;
 color=15.5*x4*x2-40.14*x4*x+31.96*x4-6.868*x2*x+.4298*x2+.1191*x-.00232;
 color=clamp(toSRGB*pow(max(outset*color,vec3(0.0)),vec3(2.2)),0.0,1.0);
 return mix(12.92*color,1.055*pow(color,vec3(1.0/2.4))-.055,step(vec3(.0031308),color));
}
void main() {
 vec3 n=normalize(studioNormal);
 vec2 direction=vec2(atan(n.z,n.x)/6.2831853+.5,asin(clamp(n.y,-1.0,1.0))/3.14159265+.5);
 vec4 light=texture2D(studio,direction);
 vec4 surface=texture2D(atlas,gl_TexCoord[0].xy);
 if (surface.a==0.0) discard;
 // Calibrated against the neutral Idle sticker. Keep the dark violet satin
 // and warm bow readable instead of adding the porcelain sheen to every material.
 float albedoLuma=dot(surface.rgb,vec3(.2126,.7152,.0722));
 float material=smoothstep(.10,.60,albedoLuma);
 float bodyLight=pixMaterial==1 ? pixelBodyLight(n,studioPoint) :
   pixMaterial>=3 && pixMaterial<=4 ? bowLight(n,studioPoint,pixMaterial==4) :
   pixMaterial>=5 ? headphoneDepth(n,pixMaterial==7) : 1.0;
 vec3 mapped=agx(surface.rgb*light.rgb*bodyLight+light.aaa*mix(.261,1.0,material));
 float luma=dot(mapped,vec3(.2126,.7152,.0722));
 mapped=clamp(vec3(luma)+(mapped-luma)*mix(1.08,1.0,material),0.0,1.0);
 float violet=smoothstep(.012,.060,surface.b-surface.g)*smoothstep(-.005,.027,surface.b-surface.r)*(1.0-material);
 float warm=smoothstep(.055,.160,surface.r-surface.g)*smoothstep(.012,.052,surface.g-surface.b);
 // Glancing reflection from the upper softbox follows the surface normals.
 float strip=pow(max(0.0,n.y),4.5)*smoothstep(-.50,.12,n.z);
 float porcelain=pow(max(0.0,dot(n,normalize(vec3(.35,.78,.34)))),12.0);
 mapped=clamp(mapped+violet*(vec3(.020,.025,.004)+strip*vec3(.17,.17,.19))

   -warm*vec3(.035,.055,.055) + (pixMaterial==1 ? .055*porcelain+pixelVelvet(n) :
     pixMaterial==2 ? eyeSoftbox(n,albedoLuma) :
     pixMaterial>=3 && pixMaterial<=4 ? bowSatin(n,pixMaterial==4) : 0.0),0.0,1.0);
 if (pixMaterial==1) mapped=mix(mapped,vec3(.965,.972,.99),crownReflection(n,meshPoint));
 if (pixMaterial==8) mapped=clamp(mapped+cupSatin(n)*vec3(.83,.79,.97),0.0,1.0);
 if (pixMaterial==5 || pixMaterial==6) mapped=mix(mapped,vec3(.84,.80,.94),headbandReflection(n,meshNormal,meshPoint,pixMaterial==6));
 gl_FragColor=vec4(mapped*(straightAlpha!=0?1.0:surface.a),surface.a);
}
)GLSL";

#define PIX_GL(result,name,...) result (APIENTRY *name)(__VA_ARGS__)=nullptr
#define PIX_LOAD(name) name=reinterpret_cast<decltype(name)>(wglGetProcAddress("gl" #name)); if (!name) return false
struct GL {
 PIX_GL(GLuint,CreateShader,GLenum);
 PIX_GL(void,ShaderSource,GLuint,GLsizei,const char* const*,const GLint*);
 PIX_GL(void,CompileShader,GLuint);
 PIX_GL(void,GetShaderiv,GLuint,GLenum,GLint*);
 PIX_GL(void,DeleteShader,GLuint);
 PIX_GL(GLuint,CreateProgram);
 PIX_GL(void,AttachShader,GLuint,GLuint);
 PIX_GL(void,LinkProgram,GLuint);
 PIX_GL(void,GetProgramiv,GLuint,GLenum,GLint*);
 PIX_GL(void,DeleteProgram,GLuint);
 PIX_GL(void,UseProgram,GLuint);
 PIX_GL(GLint,GetUniformLocation,GLuint,const char*);
 PIX_GL(void,Uniform1i,GLint,GLint);
 PIX_GL(void,Uniform4fv,GLint,GLsizei,const GLfloat*);
 PIX_GL(void,ActiveTexture,GLenum);
 PIX_GL(void,ClientActiveTexture,GLenum);
 PIX_GL(void,BindBuffer,GLenum,GLuint);
 bool load() {
  PIX_LOAD(CreateShader); PIX_LOAD(ShaderSource); PIX_LOAD(CompileShader); PIX_LOAD(GetShaderiv);
  PIX_LOAD(DeleteShader); PIX_LOAD(CreateProgram); PIX_LOAD(AttachShader); PIX_LOAD(LinkProgram);
  PIX_LOAD(GetProgramiv); PIX_LOAD(DeleteProgram); PIX_LOAD(UseProgram); PIX_LOAD(GetUniformLocation);
  PIX_LOAD(Uniform1i); PIX_LOAD(Uniform4fv); PIX_LOAD(ActiveTexture); PIX_LOAD(ClientActiveTexture); PIX_LOAD(BindBuffer);
  return true;
 }
 GLuint compile(GLenum type,const char* source) const {
  const GLuint shader=CreateShader(type);
  ShaderSource(shader,1,&source,nullptr);
  CompileShader(shader);
  GLint status=0;
  GetShaderiv(shader,0x8B81,&status);
  if (status) return shader;
  DeleteShader(shader);
  return 0;
 }
};
#undef PIX_GL
#undef PIX_LOAD

Vec rotateX(Vec v,float radians) {
 const float c=std::cos(radians),s=std::sin(radians);return {v.x,v.y*c-v.z*s,v.y*s+v.z*c};
}
Vec rotateY(Vec v,float radians) {
 const float c=std::cos(radians),s=std::sin(radians);return {v.x*c+v.z*s,v.y,-v.x*s+v.z*c};
}
Vec rotateZ(Vec v,float radians) {
 const float c=std::cos(radians),s=std::sin(radians);return {v.x*c-v.y*s,v.x*s+v.y*c,v.z};
}
constexpr float radians=pi/180.f;
void transform(const Pose& pose) {
 glTranslatef(pose.position.x,pose.position.y,pose.position.z);
 glRotatef(pose.rotation.z,0,0,1);
 glRotatef(pose.rotation.y,0,1,0);
 glRotatef(pose.rotation.x,1,0,0);
 glScalef(pose.scale.x,pose.scale.y,pose.scale.z);
}
}

struct Renderer::State {
 Asset asset;
 GL gl;
 std::vector<Pose> pose;
 std::unique_ptr<PoseMixer> mixer;
 GLuint program=0, textures[4]{};
 unsigned boundAtlas=2,boundMaterial=3;
 GLint materialUniform=-1,contactUniform=-1,bowUniform=-1;
 Vec center, lower{1e6f,1e6f,1e6f}, upper{-1e6f,-1e6f,-1e6f};
 float radius=1,yaw=0,pitch=0;
 Vec lookTarget{},lookPose{},elastic{};
 double lookSince=0,lastLookFrame=-1;

 void uploadContacts() {
  std::array<float,maxContacts*4> viewContacts{};
  std::array<float,4> bowContact{};
  for (size_t i=0;i<asset.contacts.size();++i) {
   const auto index=asset.contacts[i];
   const auto& source=asset.nodes[index];
   Vec point=source.contact;
   float size=source.contactRadius;
   // Same scale and ZYX Euler order as the OpenGL model transform.
   for (int n=static_cast<int>(index);n>=0;n=asset.nodes[n].parent) {
    const auto& key=pose[n];
    point={point.x*key.scale.x,point.y*key.scale.y,point.z*key.scale.z};
    point=rotateZ(rotateY(rotateX(point,key.rotation.x*radians),key.rotation.y*radians),key.rotation.z*radians)+key.position;
    size*=std::max({std::abs(key.scale.x),std::abs(key.scale.y),std::abs(key.scale.z)});
   }
   const auto view=viewDirection(rotateX(rotateY(point-center,yaw+lookPose.x*.155f),pitch+lookPose.y*.105f));
   const float viewX=(1.f+elastic.x)*view.x+elastic.y*view.y,viewY=elastic.y*view.x+(1.f+elastic.z)*view.y;
   size*=1.f+std::max({std::abs(elastic.x),std::abs(elastic.y),std::abs(elastic.z)});
   viewContacts[i*4]=viewX;viewContacts[i*4+1]=viewY;
   viewContacts[i*4+2]=view.z-50.f;viewContacts[i*4+3]=size;
   if (source.material==4) bowContact={viewX,viewY,view.z-50.f,size};
  }
  gl.Uniform4fv(contactUniform,static_cast<GLsizei>(maxContacts),viewContacts.data());
  gl.Uniform4fv(bowUniform,1,bowContact.data());
 }
 void visit(int index,bool bounds) {
  const auto& node=asset.nodes[index];
  glPushMatrix();
  transform(pose[index]);
  if (!node.indices.empty()) {
   if (bounds) {
    float m[16];
    glGetFloatv(GL_MODELVIEW_MATRIX,m);
    for (size_t i=0;i<node.vertices.size();i+=3) {
     const float x=node.vertices[i],y=node.vertices[i+1],z=node.vertices[i+2];
     const Vec p{m[0]*x+m[4]*y+m[8]*z+m[12],m[1]*x+m[5]*y+m[9]*z+m[13],m[2]*x+m[6]*y+m[10]*z+m[14]};
     lower={std::min(lower.x,p.x),std::min(lower.y,p.y),std::min(lower.z,p.z)};
     upper={std::max(upper.x,p.x),std::max(upper.y,p.y),std::max(upper.z,p.z)};
    }
   } else {
    if (boundAtlas!=node.texture) {
     gl.ActiveTexture(0x84C0);
     glBindTexture(GL_TEXTURE_2D,textures[node.texture]);
     boundAtlas=node.texture;
    }
    if (boundMaterial!=node.material) {
     gl.Uniform1i(materialUniform,static_cast<GLint>(node.material));
     boundMaterial=node.material;
    }
    glVertexPointer(3,GL_FLOAT,0,node.vertices.data());
    glNormalPointer(GL_FLOAT,0,node.normals.data());
    glTexCoordPointer(2,GL_FLOAT,0,node.uv.data());
    glDrawElements(GL_TRIANGLES,static_cast<GLsizei>(node.indices.size()),GL_UNSIGNED_INT,node.indices.data());
   }
  }
  for (const int child:node.children) visit(child,bounds);
  glPopMatrix();
 }
 void roots(bool bounds) {
  for (size_t i=0;i<asset.nodes.size();++i)
   if (asset.nodes[i].parent<0) visit(static_cast<int>(i),bounds);
 }
};

Renderer::Renderer():state(std::make_unique<State>()) {}
Renderer::~Renderer()=default;

bool Renderer::initialize(bool straightAlpha) {
 auto& s=*state;
 if (!s.gl.load()) return false;
 try { s.asset=readAsset(); }
 catch (const std::exception&) { return false; }
 s.pose.clear();
 for (const auto& node:s.asset.nodes) s.pose.push_back({node.position,node.rotation,node.scale});
 s.mixer=std::make_unique<PoseMixer>(s.asset.clips,s.pose);
 glMatrixMode(GL_MODELVIEW);
 glPushMatrix();
 glLoadIdentity();
 s.roots(true);
 glPopMatrix();
 s.center=(s.lower+s.upper)*.5f;
 const Vec span=s.upper-s.lower;
 s.radius=std::max({span.x,span.y,span.z})*.67f;
 const GLuint vertex=s.gl.compile(0x8B31,vertexShader), fragment=s.gl.compile(0x8B30,fragmentShader);
 if (vertex && fragment) {
  s.program=s.gl.CreateProgram();
  s.gl.AttachShader(s.program,vertex);
  s.gl.AttachShader(s.program,fragment);
  s.gl.LinkProgram(s.program);
 }
 if (vertex) s.gl.DeleteShader(vertex);
 if (fragment) s.gl.DeleteShader(fragment);
 GLint linked=0;
 if (s.program) s.gl.GetProgramiv(s.program,0x8B82,&linked);
 if (!linked) { release(); return false; }
 glGenTextures(4,s.textures);
 if (!loadAtlas(s.textures[0],502) || !loadAtlas(s.textures[1],503) || !loadAtlas(s.textures[2],504)) { release(); return false; }
 glBindTexture(GL_TEXTURE_2D,s.textures[3]);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MIN_FILTER,GL_LINEAR);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MAG_FILTER,GL_LINEAR);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_S,GL_REPEAT);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_T,0x812F);
 const auto lighting=studioLighting();
 glTexImage2D(GL_TEXTURE_2D,0,0x881A,128,64,0,GL_RGBA,GL_FLOAT,lighting.data());
 s.gl.UseProgram(s.program);
 s.gl.Uniform1i(s.gl.GetUniformLocation(s.program,"atlas"),0);
 s.gl.Uniform1i(s.gl.GetUniformLocation(s.program,"straightAlpha"),straightAlpha?1:0);
 s.gl.Uniform1i(s.gl.GetUniformLocation(s.program,"studio"),1);
 s.materialUniform=s.gl.GetUniformLocation(s.program,"pixMaterial");
 s.contactUniform=s.gl.GetUniformLocation(s.program,"pixContact[0]");
 s.bowUniform=s.gl.GetUniformLocation(s.program,"pixBowKnot");
 s.gl.UseProgram(0);
 return glGetError()==GL_NO_ERROR;
}

void Renderer::release() {
 auto& s=*state;
 if (s.program) s.gl.DeleteProgram(s.program);
 s.program=0;
 glDeleteTextures(4,s.textures);
 s.textures[0]=s.textures[1]=s.textures[2]=s.textures[3]=0;
 s.mixer.reset();
}

void Renderer::draw(double seconds,bool reducedMotion,float framing) {
 auto& s=*state;
 s.mixer->draw(seconds,reducedMotion,s.pose);
 const float elapsed=static_cast<float>(s.lastLookFrame<0?0.:std::clamp(seconds-s.lastLookFrame,0.,.08));
 s.lastLookFrame=seconds;
 if (reducedMotion) {s.lookPose={};s.elastic={};}
 else {
  s.lookPose=s.lookPose+(s.lookTarget-s.lookPose)*(1.f-std::exp(-elapsed*11.5f));
  const float attention=std::clamp(std::sqrt(s.lookPose.dot(s.lookPose))*1.4f,0.f,1.f);
  const float rhythm=static_cast<float>(std::fmod(std::max(0.,seconds-s.lookSince),3.35));
  const float squint=ease((rhythm-1.25f)/.24f)*ease((2.16f-rhythm)/.36f)*attention;
  for (size_t i=0;i<s.asset.nodes.size();++i) if (s.asset.nodes[i].material==2) {
   auto& p=s.pose[i];
   p.position.x+=s.lookPose.x*.125f;
   p.position.y-=s.lookPose.y*.085f;
   p.scale.y*=1.f-.24f*squint;
  }
 }
 GLint previousProgram=0,previousVertices=0,previousIndices=0;
 glGetIntegerv(0x8B8D,&previousProgram);
 glGetIntegerv(0x8894,&previousVertices);
 glGetIntegerv(0x8895,&previousIndices);
 glPushAttrib(GL_ENABLE_BIT|GL_DEPTH_BUFFER_BIT|GL_POLYGON_BIT|GL_TEXTURE_BIT|GL_TRANSFORM_BIT);
 glPushClientAttrib(GL_CLIENT_VERTEX_ARRAY_BIT);
 glDisable(GL_BLEND);
 glEnable(GL_DEPTH_TEST);
 glDepthMask(GL_TRUE);
 glEnable(GL_CULL_FACE);
 glCullFace(GL_BACK);
 glFrontFace(GL_CCW);
 s.gl.BindBuffer(0x8892,0);
 s.gl.BindBuffer(0x8893,0);
 s.gl.ClientActiveTexture(0x84C0);
 glEnableClientState(GL_VERTEX_ARRAY);
 glEnableClientState(GL_NORMAL_ARRAY);
 glEnableClientState(GL_TEXTURE_COORD_ARRAY);
 s.gl.ActiveTexture(0x84C0);
 glBindTexture(GL_TEXTURE_2D,s.textures[0]);
 s.gl.ActiveTexture(0x84C1);
 glBindTexture(GL_TEXTURE_2D,s.textures[3]);
 s.boundAtlas=0;
 s.boundMaterial=3;
 s.gl.UseProgram(s.program);
 s.uploadContacts();
 glMatrixMode(GL_PROJECTION);
 glPushMatrix();
 glLoadIdentity();
 const float radius=s.radius*framing;
 glOrtho(-radius,radius,-radius,radius,.1,200);
 glMatrixMode(GL_MODELVIEW);
 glPushMatrix();
 const float view[16]={cameraRight.x,cameraUp.x,camera.x,0,cameraRight.y,cameraUp.y,camera.y,0,
  cameraRight.z,cameraUp.z,camera.z,0,0,0,-50,1};
 const float deformation[16]={1.f+s.elastic.x,s.elastic.y,0,0,s.elastic.y,1.f+s.elastic.z,0,0,0,0,1,0,0,0,0,1};
 glLoadMatrixf(deformation);
 glMultMatrixf(view);
 glRotatef((s.pitch+s.lookPose.y*.105f)*180/pi,1,0,0);
 glRotatef((s.yaw+s.lookPose.x*.155f)*180/pi,0,1,0);
 glTranslatef(-s.center.x,-s.center.y,-s.center.z);
 s.roots(false);
 glPopMatrix();
 glMatrixMode(GL_PROJECTION);
 glPopMatrix();
 s.gl.UseProgram(static_cast<GLuint>(previousProgram));
 glPopClientAttrib();
 s.gl.BindBuffer(0x8892,static_cast<GLuint>(previousVertices));
 s.gl.BindBuffer(0x8893,static_cast<GLuint>(previousIndices));
 glPopAttrib();
}

void Renderer::look(float x,float y,double seconds) {
 auto& s=*state;
 if (s.lookTarget.dot(s.lookTarget)<.0001f && (x*x+y*y)>.0001f) s.lookSince=seconds;
 s.lookTarget={std::clamp(x,-1.f,1.f),std::clamp(y,-1.f,1.f),0};
}
void Renderer::deform(float xx,float xy,float yy) {
 state->elastic={std::clamp(xx,-.12f,.12f),std::clamp(xy,-.12f,.12f),std::clamp(yy,-.12f,.12f)};
}
void Renderer::rotate(float dx,float dy) {
 state->yaw=std::fmod(state->yaw+dx*.013f,2*pi);
 state->pitch=std::clamp(state->pitch+dy*.013f,-1.2f,1.2f);
}
void Renderer::react(double seconds) {
 if (state->mixer) state->mixer->trigger(seconds);
}
bool Renderer::play(const char* name,double seconds,bool reducedMotion,bool cut) {
 return name && state->mixer->play(name,seconds,reducedMotion,cut);
}
float Renderer::duration(const char* name) const {
 for (const auto& clip:state->asset.clips) if (clip.name==name) return clip.duration;
 return 0;
}
bool Renderer::moving(double seconds,bool reducedMotion) const {
 return state->mixer && state->mixer->moving(seconds,reducedMotion);
}
}
