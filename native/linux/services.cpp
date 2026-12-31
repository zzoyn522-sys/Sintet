#include "frame.h"
#include "language.h"
#include "screenshot.h"
#include "audio.h"
#include "media.h"
#include "../social.h"
#include <gdk-pixbuf/gdk-pixbuf.h>
#include <gio/gio.h>
#include <cairo/cairo.h>
#include <mutex>
#include <atomic>

namespace SintetPreviewScene {
asm(".pushsection .rodata\n"
    "sintet_lobby: .incbin \"native/lobby-cover.png\"\nsintet_lobby_end:\n"
    "sintet_scene: .incbin \"native/preview-scene.jpg\"\nsintet_scene_end:\n.popsection");
extern "C" const unsigned char sintet_lobby[],sintet_lobby_end[],sintet_scene[],sintet_scene_end[];
Scene Load(unsigned maxWidth,int id){
 Scene s;
 GdkPixbuf* pix=nullptr;
 if(id==103){
  auto surface=cairo_image_surface_create(CAIRO_FORMAT_ARGB32,160,140);
  auto c=cairo_create(surface);
  cairo_scale(c,.2,.2);cairo_translate(c,-80,-130);
  cairo_move_to(c,270,130);cairo_line_to(c,470,130);cairo_curve_to(c,509,130,540,161,540,200);
  cairo_line_to(c,540,330);cairo_line_to(c,410,330);cairo_curve_to(c,333,330,270,393,270,470);
  cairo_line_to(c,270,590);cairo_line_to(c,150,590);cairo_curve_to(c,111,590,80,559,80,520);
  cairo_line_to(c,80,320);cairo_curve_to(c,80,220,170,130,270,130);cairo_close_path(c);
  cairo_move_to(c,490,430);cairo_line_to(c,810,430);cairo_curve_to(c,849,430,880,461,880,500);
  cairo_line_to(c,880,650);cairo_curve_to(c,880,750,800,830,700,830);
  cairo_line_to(c,440,830);cairo_curve_to(c,401,830,370,799,370,760);cairo_line_to(c,370,550);
  cairo_curve_to(c,370,480,420,430,490,430);cairo_close_path(c);
  cairo_rectangle(c,480,590,130,130);cairo_rectangle(c,670,530,110,110);
  cairo_set_fill_rule(c,CAIRO_FILL_RULE_EVEN_ODD);cairo_set_source_rgb(c,1,1,1);cairo_fill(c);
  cairo_destroy(c);cairo_surface_flush(surface);
  pix=gdk_pixbuf_new(GDK_COLORSPACE_RGB,true,8,160,140);
  memcpy(gdk_pixbuf_get_pixels(pix),cairo_image_surface_get_data(surface),160*140*4);
  cairo_surface_destroy(surface);
 }else{
  auto stream=g_memory_input_stream_new_from_data(id==102?sintet_lobby:sintet_scene,
    id==102?sintet_lobby_end-sintet_lobby:sintet_scene_end-sintet_scene,nullptr);
  pix=gdk_pixbuf_new_from_stream_at_scale(stream,maxWidth?int(maxWidth):-1,-1,true,nullptr,nullptr);
  g_object_unref(stream);
 }
 if(!pix)return {};
 auto rgba=gdk_pixbuf_add_alpha(pix,false,0,0,0);
 g_object_unref(pix);
 s.width=gdk_pixbuf_get_width(rgba);s.height=gdk_pixbuf_get_height(rgba);
 glGenTextures(1,&s.texture);glBindTexture(GL_TEXTURE_2D,s.texture);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MIN_FILTER,GL_LINEAR);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MAG_FILTER,GL_LINEAR);
 glTexImage2D(GL_TEXTURE_2D,0,GL_RGBA,s.width,s.height,0,GL_RGBA,GL_UNSIGNED_BYTE,gdk_pixbuf_get_pixels(rgba));
 g_object_unref(rgba);
 return s;
}
}
namespace SintetScreenshot {
namespace fs=std::filesystem;
static bool pending;
static std::shared_ptr<Gallery> gallery=std::make_shared<Gallery>();
static std::shared_ptr<Image> selected;
static std::string notice;
static ULONGLONG until;
static void notify(std::string msg){notice=msg;until=GetTickCount64()+2600;}
void Start(){}
void Stop(){}
void Request(){pending=true;}
const char* Notice(){return GetTickCount64()<until?notice.c_str():nullptr;}
void RefreshGallery(){
 auto list=std::make_shared<Gallery>();
 std::error_code e;
 for(fs::directory_iterator it("screenshots",e),end;!e&&it!=end;it.increment(e)){
  auto p=it->path();
  if(p.extension()!=".png"||it->is_symlink(e)||!it->is_regular_file(e))continue;
  auto name=p.stem().string();
  list->push_back({wide(p.string()),name,name.substr(0,10),static_cast<ULONGLONG>(it->last_write_time(e).time_since_epoch().count())});
 }
 std::sort(list->begin(),list->end(),[](auto&a,auto&b){return a.modified>b.modified;});
 gallery=list;
}
std::shared_ptr<const Gallery> Catalog(){return gallery;}
void Capture(HWND){
 if(!pending)return;
 pending=false;
 int w,h;glfwGetFramebufferSize(glfwGetCurrentContext(),&w,&h);
 if(w<=0||h<=0||size_t(w)*h>40000000)return;
 auto p=gdk_pixbuf_new(GDK_COLORSPACE_RGB,true,8,w,h);
 if(!p)return;
 glReadPixels(0,0,w,h,GL_RGBA,GL_UNSIGNED_BYTE,gdk_pixbuf_get_pixels(p));
 auto flipped=gdk_pixbuf_flip(p,false);g_object_unref(p);
 std::error_code e;fs::create_directories("screenshots",e);
 auto now=time(nullptr);tm t{};localtime_r(&now,&t);
 char stamp[48];strftime(stamp,sizeof(stamp),"screenshots/%Y-%m-%d_%H.%M.%S",&t);
 auto path=std::string(stamp)+"_"+std::to_string(GetTickCount64())+".png";
 bool ok=!e&&gdk_pixbuf_save(flipped,path.c_str(),"png",nullptr,"compression","2",nullptr);
 g_object_unref(flipped);
 notify(ok?OverlayText("Снимок сохранён"):OverlayText("Не удалось сохранить снимок"));
 if(ok)RefreshGallery();
}
static std::shared_ptr<Image> load(const std::wstring& filename,int size){
 auto p=gdk_pixbuf_new_from_file_at_scale(utf8(filename).c_str(),size,size,true,nullptr);
 if(!p)return {};
 auto rgba=gdk_pixbuf_add_alpha(p,false,0,0,0);g_object_unref(p);
 auto image=std::make_shared<Image>();
 image->width=gdk_pixbuf_get_width(rgba);image->height=gdk_pixbuf_get_height(rgba);
 image->filename=filename;image->label=fs::path(utf8(filename)).stem().string();
 auto data=gdk_pixbuf_get_pixels(rgba);
 image->rgba.assign(data,data+image->width*image->height*4);g_object_unref(rgba);
 return image;
}
std::vector<std::shared_ptr<const Image>> Thumbnails(const std::shared_ptr<const Gallery>& list,size_t page){
 static std::shared_ptr<const Gallery> last;
 static size_t index;
 static std::vector<std::shared_ptr<const Image>> cache;
 if(last!=list||page!=index){
  last=list;index=page;cache.clear();
  for(size_t i=page*PageSize;i<list->size()&&cache.size()<PageSize;i++)cache.push_back(load((*list)[i].filename,300));
 }
 return cache;
}
void OpenImage(const std::wstring& name){selected=load(name,2560);}
std::shared_ptr<const Image> Selected(){return selected;}
void CopyImage(HWND,const std::wstring& name){
 auto file=utf8(name);
 const char* cmd[]={"xclip","-selection","clipboard","-t","image/png","-i",file.c_str(),nullptr};
 gboolean ok=g_spawn_async(nullptr,const_cast<char**>(cmd),nullptr,G_SPAWN_SEARCH_PATH,nullptr,nullptr,nullptr,nullptr);
 notify(ok?OverlayText("Снимок скопирован"):"xclip unavailable");
}
}
#include "desktop.inc"
