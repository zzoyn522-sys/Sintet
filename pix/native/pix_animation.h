#pragma once
#include <algorithm>
#include <cmath>
#include <string>
#include <string_view>
#include <vector>

namespace SintetPix {
struct Vec {
 float x=0, y=0, z=0;
 Vec operator+(Vec b) const { return {x+b.x,y+b.y,z+b.z}; }
 Vec operator-(Vec b) const { return {x-b.x,y-b.y,z-b.z}; }
 Vec operator*(float n) const { return {x*n,y*n,z*n}; }
 float dot(Vec b) const { return x*b.x+y*b.y+z*b.z; }
 Vec cross(Vec b) const { return {y*b.z-z*b.y,z*b.x-x*b.z,x*b.y-y*b.x}; }
 Vec unit() const { return *this*(1/std::sqrt(dot(*this))); }
};
struct Key { float time; Vec value; unsigned curve; };
struct Track { unsigned node, channel; std::vector<Key> keys; };
struct Clip { std::string name; unsigned mode=0; float duration=0; std::vector<Track> tracks; };
struct Pose { Vec position, rotation, scale; };
inline Vec& channel(Pose& p,unsigned i) { return i==0?p.position:i==1?p.rotation:p.scale; }
inline const Vec& channel(const Pose& p,unsigned i) { return i==0?p.position:i==1?p.rotation:p.scale; }
inline Vec angleDelta(Vec d) {
 return {std::remainder(d.x,360.f),std::remainder(d.y,360.f),std::remainder(d.z,360.f)};
}
inline float ease(float v) { v=std::clamp(v,0.f,1.f); return v*v*(3-2*v); }
inline Vec sample(const std::vector<Key>& keys,float time) {
 const auto next=std::upper_bound(keys.begin(),keys.end(),time,[](float t,const Key& k){return t<k.time;});
 if (next==keys.begin()) return keys.front().value;
 if (next==keys.end()) return keys.back().value;
 const auto& a=*(next-1);
 if (a.curve==1) return a.value;
 const auto& b=*next;
 const float f=(time-a.time)/(b.time-a.time);
 if (a.curve!=2) return a.value+(b.value-a.value)*f;
 const Vec p=next-1==keys.begin()?a.value:(next-2)->value;
 const Vec q=b.value, r=next+1==keys.end()?b.value:(next+1)->value;
 return (a.value*2+(q-p)*f+(p*2-a.value*5+q*4-r)*(f*f)+(a.value*3-p-q*3+r)*(f*f*f))*.5f;
}
class PoseMixer {
 const std::vector<Clip>& clips;
 std::vector<Pose> rest, stateFrom, stateScratch, reactionFrom, reactionScratch;
 std::vector<size_t> clicks;
 size_t active=0, click=0, nextClick=0;
 double stateStart=0, clickStart=0;
 float blendTime=.25f, clickBlend=.09f;
 bool changing=false;
 static float elapsed(double time,double start) { return static_cast<float>(std::max(0.,time-start)); }
 void sampleState(double time,bool reduced,std::vector<Pose>& target) const {
  const auto& clip=clips[active];
  const float t=active?elapsed(time,stateStart):static_cast<float>(std::max(0.,time));
  const float phase=clip.mode==1?(reduced?0.f:std::fmod(t,clip.duration)):
   (reduced?clip.duration:std::min(t,clip.duration));
  target=rest;
  for (const auto& track:clip.tracks) {
   const Vec v=sample(track.keys,phase);
   Vec& out=channel(target[track.node],track.channel);
   out=track.channel==2?v:out+v;
  }
  const float weight=changing?ease(elapsed(time,stateStart)/blendTime):1.f;
  if (weight<1.f) for (size_t i=0;i<target.size();++i) for (unsigned j=0;j<3;++j) {
   const Vec v=channel(target[i],j), from=channel(stateFrom[i],j);
   channel(target[i],j)=from+(j==1?angleDelta(v-from):v-from)*weight;
  }
 }
 void sampleClick(double time,std::vector<Pose>& offsets) const {
  std::fill(offsets.begin(),offsets.end(),Pose{});
  if (!click) return;
  const auto& clip=clips[click];
  const float t=elapsed(time,clickStart);
  if (t>=clip.duration) return;
  const float entry=ease(t/clickBlend), end=ease((clip.duration-t)/.13f);
  if (entry<1.f) for (size_t i=0;i<offsets.size();++i) for (unsigned j=0;j<3;++j)
   channel(offsets[i],j)=channel(reactionFrom[i],j)*(1.f-entry);
  for (const auto& track:clip.tracks) {
   Vec d=sample(track.keys,t)-track.keys.front().value;
   if (track.channel==1) d=angleDelta(d);
   auto& out=channel(offsets[track.node],track.channel);
   out=out+d*(entry*end);
  }
 }
 void startClick(size_t which,double now) {
  const bool interrupted=click && elapsed(now,clickStart)<clips[click].duration;
  sampleClick(now,reactionScratch);
  reactionFrom.swap(reactionScratch);
  click=which;
  clickStart=now;
  clickBlend=interrupted?.14f:.09f;
 }
public:
 PoseMixer(const std::vector<Clip>& source,const std::vector<Pose>& base):clips(source),rest(base),
  stateFrom(base),stateScratch(base),reactionFrom(base.size()),reactionScratch(base.size()) {
  for (size_t i=1;i<clips.size();++i) if (clips[i].name.rfind("click_",0)==0) clicks.push_back(i);
 }
 void trigger(double now) {
  if (!clicks.empty()) startClick(clicks[nextClick++%clicks.size()],now);
 }
 bool play(std::string_view name,double now,bool reduced,bool cut=false) {
  const auto it=std::find_if(clips.begin(),clips.end(),[&](const Clip& c){return std::string_view(c.name)==name;});
  if (it==clips.end()) return false;
  const auto index=static_cast<size_t>(it-clips.begin());
  if (it->name.rfind("click_",0)==0) {startClick(index,now);return true;}
  if (index==active && !cut) return false;
  sampleState(now,reduced,stateScratch);
  stateFrom.swap(stateScratch);
  active=index; stateStart=now; changing=!cut;
  if(cut)click=0;
  blendTime=reduced?.12f:(index?.26f:.32f);
  return true;
 }
 bool moving(double now,bool reduced) const {
  return !reduced || (changing && elapsed(now,stateStart)<blendTime)
   || (click && elapsed(now,clickStart)<clips[click].duration);
 }
 void draw(double now,bool reduced,std::vector<Pose>& out) {
  sampleState(now,reduced,out);
  sampleClick(now,reactionScratch);
  for (size_t i=0;i<out.size();++i) {
   out[i].position=out[i].position+reactionScratch[i].position;
   out[i].rotation=out[i].rotation+reactionScratch[i].rotation;
   const Vec v=out[i].scale+reactionScratch[i].scale;
   out[i].scale={std::max(.001f,v.x),std::max(.001f,v.y),std::max(.001f,v.z)};
  }
 }
};
}
