// Desktop IPC runs off Minecraft's render thread. Do not start a bus on
// machines without a desktop session.
namespace SintetMedia {
namespace {
std::mutex lock;
std::thread worker;
std::atomic<bool> done{false};
Track current;
std::string player,trackID;
std::shared_ptr<const Cover> loadArtwork(const std::string& uri){
 GdkPixbuf* image=nullptr;
 if(uri.compare(0,8,"https://")==0){
  // The launcher downloads and resizes web art; Minecraft makes no requests.
  const auto png=SintetSocial::RemoteCover(uri);
  if(png.empty())return {};
  GInputStream* stream=g_memory_input_stream_new_from_data(png.data(),png.size(),nullptr);
  image=gdk_pixbuf_new_from_stream(stream,nullptr,nullptr);
  g_object_unref(stream);
 }else if(uri.compare(0,8,"file:///")==0){
  gchar* path=g_filename_from_uri(uri.c_str(),nullptr,nullptr);
  if(!path)return {};
  std::error_code err;
  if(std::filesystem::is_regular_file(path,err)&&std::filesystem::file_size(path,err)<8388608)
   image=gdk_pixbuf_new_from_file_at_scale(path,192,192,true,nullptr);
  g_free(path);
 }
 if(!image)return {};
 auto rgba=gdk_pixbuf_add_alpha(image,false,0,0,0);
 g_object_unref(image);
 if(!rgba)return {};
 auto cover=std::make_shared<Cover>();
 cover->width=gdk_pixbuf_get_width(rgba);cover->height=gdk_pixbuf_get_height(rgba);
 auto pixels=gdk_pixbuf_get_pixels(rgba);
 cover->rgba.assign(pixels,pixels+cover->width*cover->height*4);
 g_object_unref(rgba);
 return cover;
}
struct Command {uint64_t generation; Action action;double seconds;};
std::vector<Command> commands;
using Reply=std::unique_ptr<GVariant,decltype(&g_variant_unref)>;
constexpr auto iface="org.mpris.MediaPlayer2.Player";
void loop(){
 auto bus=g_bus_get_sync(G_BUS_TYPE_SESSION,nullptr,nullptr);
 if(!bus)return;
 auto call=[&](const char* name,const char* api,const char* method,GVariant* args){
  auto path=strcmp(api,"org.freedesktop.DBus")?"/org/mpris/MediaPlayer2":"/org/freedesktop/DBus";
  return Reply(g_dbus_connection_call_sync(bus,name,path,api,method,args,nullptr,
   G_DBUS_CALL_FLAGS_NO_AUTO_START,400,nullptr,nullptr),g_variant_unref);
 };
 while(!done){
  std::vector<Command> queue;
  {std::lock_guard<std::mutex> guard(lock);queue.swap(commands);}
  for(auto& cmd:queue){
   if(done||cmd.generation!=current.generation||player.empty())continue;
   if(cmd.action==Action::Seek){
    if(!trackID.empty())call(player.c_str(),iface,"SetPosition",g_variant_new("(ox)",trackID.c_str(),gint64(cmd.seconds*1e6)));
   }else call(player.c_str(),iface,cmd.action==Action::Next?"Next":cmd.action==Action::Previous?"Previous":"PlayPause",nullptr);
  }
  auto names=call("org.freedesktop.DBus","org.freedesktop.DBus","ListNames",nullptr);
  Track t;
  std::string name,id,art;
  if(names){
   Reply items(g_variant_get_child_value(names.get(),0),g_variant_unref);
   GVariantIter it;
   g_variant_iter_init(&it,items.get());
   const char* entry;
   while(!done&&g_variant_iter_next(&it,"&s",&entry)){
    if(!g_str_has_prefix(entry,"org.mpris.MediaPlayer2."))continue;
    auto result=call(entry,"org.freedesktop.DBus.Properties","GetAll",g_variant_new("(s)",iface));
    if(!result)continue;
    Reply fields(g_variant_get_child_value(result.get(),0),g_variant_unref);
    auto f=fields.get();
    Reply meta(g_variant_lookup_value(f,"Metadata",G_VARIANT_TYPE_VARDICT),g_variant_unref);
    const char* title=nullptr;
    if(!meta||!g_variant_lookup(meta.get(),"xesam:title","&s",&title))continue;
    const char* status="";
    g_variant_lookup(f,"PlaybackStatus","&s",&status);
    bool playing=!strcmp(status,"Playing");
    if(!playing&&!name.empty())continue;
    const char* url="";
    g_variant_lookup(meta.get(),"mpris:artUrl","&s",&url);
    art=url;
    t={};name=entry;t.title=title;t.playing=playing;t.rate=playing?1:0;
    auto flag=[&](const char* key){gboolean v=false;return g_variant_lookup(f,key,"b",&v)&&v;};
    t.canToggle=flag(playing?"CanPause":"CanPlay");t.canPrevious=flag("CanGoPrevious");t.canNext=flag("CanGoNext");
    const char* path="";
    g_variant_lookup(meta.get(),"mpris:trackid","&o",&path);id=path;
    t.canSeek=flag("CanSeek")&&!id.empty();
    gint64 pos=0,length=0;
    g_variant_lookup(f,"Position","x",&pos);g_variant_lookup(meta.get(),"mpris:length","x",&length);
    t.position=pos/1e6;t.measuredAt=GetTickCount64();t.end=t.seekMax=length/1e6;
    Reply artists(g_variant_lookup_value(meta.get(),"xesam:artist",G_VARIANT_TYPE_STRING_ARRAY),g_variant_unref);
    if(artists&&g_variant_n_children(artists.get())){
     const char* a;g_variant_get_child(artists.get(),0,"&s",&a);t.artist=a;
    }
    if(playing)break;
   }
  }
  static std::string lastArt;
  if(art==lastArt&&(current.cover||art.compare(0,8,"https://")))t.cover=current.cover;
  else {lastArt=art;t.cover=loadArtwork(art);}
  {std::lock_guard<std::mutex> guard(lock);
   t.generation=current.generation+(player!=name||id!=trackID||current.title!=t.title);
   player=name;trackID=id;current=std::move(t);
  }
  for(int i=0;i<15&&!done;i++){Sleep(60);std::lock_guard<std::mutex> guard(lock);if(!commands.empty())break;}
 }
 g_object_unref(bus);
}
}
void Start(){if(getenv("DBUS_SESSION_BUS_ADDRESS"))worker=std::thread(loop);}
void Stop(){done=true;if(worker.joinable())worker.join();}
Track Snapshot(){std::lock_guard<std::mutex> guard(lock);return current;}
void Control(uint64_t generation,Action action,double seconds){
 std::lock_guard<std::mutex> guard(lock);
 if(commands.size()<8)commands.push_back({generation,action,seconds});
}
}
#include "vendor/nlohmann/json.hpp"
namespace SintetAudio {
namespace {
std::atomic<bool> done{false},watch{false};
std::thread worker;
std::mutex lock;
std::array<Volume,3> volumes;
struct Change {int mute=-1,level=-1;};
std::array<Change,3> changes;
bool dirty=false;
std::string pactl(std::vector<std::string> words){
 std::vector<const char*> args={"env","LC_ALL=C","timeout","1","pactl"};
 for(auto& word:words)args.push_back(word.c_str());
 args.push_back(nullptr);
 gchar* data=nullptr;
 gint code=-1;
 g_spawn_sync(nullptr,const_cast<char**>(args.data()),nullptr,GSpawnFlags(G_SPAWN_SEARCH_PATH|G_SPAWN_STDERR_TO_DEV_NULL),
  nullptr,nullptr,&data,nullptr,&code,nullptr);
 std::string result=code==0&&data?data:"";
 g_free(data);
 return result;
}
void loop(){
 while(!done){
  std::array<Change,3> commands;
  {std::lock_guard<std::mutex> guard(lock);commands=changes;changes={};dirty=false;}
  std::array<Volume,3> next{};
  for(int i=0;i<3&&!done;i++){
   auto cmd=commands[i];
   if(!watch&&cmd.mute<0&&cmd.level<0)continue;
   std::string kind=i==0?"sink":i==1?"sink-input":"source";
   std::string target=i==0?"@DEFAULT_SINK@":"@DEFAULT_SOURCE@";
   if(i==1){
    auto list=nlohmann::json::parse(pactl({"-f","json","list","sink-inputs"}),nullptr,false);
    if(!list.is_array())continue;
    target.clear();
    for(auto& item:list){
     if(!item.is_object()||!item["properties"].is_object())continue;
     if(item["properties"]["application.process.id"]==std::to_string(getpid())&&item["index"].is_number_unsigned()){
      auto& levels=item["volume"];
      if(levels.is_object()&&!levels.empty()&&levels.begin().value().is_object()){
       auto& first=levels.begin().value()["value"];
       if(first.is_number())next[i]={true,item["mute"]==true,std::clamp(first.get<float>()/65536.f,0.f,1.f)};
      }
      target=item["index"].dump();break;
     }
    }
    if(target.empty())continue;
   }
   if(cmd.mute>=0)pactl({"set-"+kind+"-mute",target,std::to_string(cmd.mute)});
   if(cmd.level>=0)pactl({"set-"+kind+"-volume",target,std::to_string(cmd.level)+"%"});
   if(i==1)continue;
   auto volume=pactl({"get-"+kind+"-volume",target});
   auto end=volume.find('%');
   if(end==std::string::npos)continue;
   auto start=volume.find_last_not_of("0123456789",end-1)+1;
   auto mute=pactl({"get-"+kind+"-mute",target});
   next[i]={true,mute.find("yes")!=std::string::npos,std::clamp(atoi(volume.c_str()+start)/100.f,0.f,1.f)};
  }
  {std::lock_guard<std::mutex> guard(lock);volumes=next;}
  for(int n=0;n<12&&!done;n++){Sleep(50);std::lock_guard<std::mutex> guard(lock);if(dirty)break;}
 }
}
}
void Start(){
 auto path=g_find_program_in_path("pactl");
 if(path){g_free(path);worker=std::thread(loop);}
}
void Stop(){done=true;if(worker.joinable())worker.join();}
void Watch(bool open,bool mixer){watch=mixer;}
std::array<Volume,3> Snapshot(){std::lock_guard<std::mutex> guard(lock);return volumes;}
void SetLevel(Target t,float value){
 if(t==Target::Voice)return;
 std::lock_guard<std::mutex> guard(lock);changes[int(t)].level=int(value*100+.5f);dirty=true;
}
void SetMuted(Target t,bool mute){
 if(t==Target::Voice)return;
 std::lock_guard<std::mutex> guard(lock);changes[int(t)].mute=mute;dirty=true;
}
}
