#pragma once

#include <algorithm>
#include <sstream>
#include <string>
#include <windows.h>
#include "vendor/imgui/imgui.h"

namespace SintetOverlayStyle {
struct Appearance {
 bool vertical=false;
 bool bottom=false;
 bool acrylic=true;
 float opacity=.72f;
 float blur=21.f;
 float dim=.21f;
 float scale=1.f;
 float width=360.f;
 float rounding=16.f;
 float controlOpacity=.76f;
 bool hideWelcome=false;
 int miniPlayer=0;
 ImVec4 surface{24.f/255,24.f/255,24.f/255,1};
 ImVec4 text{237.f/255,237.f/255,237.f/255,1};
 ImVec4 accent{210.f/255,210.f/255,210.f/255,1};
};
inline Appearance style;
inline bool preview=false;
inline constexpr float secondaryTextSize=18.f;

inline ImVec4 Blend(ImVec4 a,ImVec4 b,float amount){
 return {a.x+(b.x-a.x)*amount,a.y+(b.y-a.y)*amount,a.z+(b.z-a.z)*amount,a.w};
}

inline ImVec4 Surface(float amount){return Blend(style.surface,style.text,amount);}
inline ImVec4 Accent(float amount){return Blend(style.surface,style.accent,amount);}

// Inner controls let their panel's already blurred surface show through.
inline ImVec4 ControlFill(ImVec4 color,float opacity=.76f){
 if(style.opacity<1.f||style.controlOpacity!=.76f)
  color.w*=std::clamp(style.controlOpacity+(opacity-.76f),0.f,1.f);
 return color;
}

inline ImVec2 DrawTitleTile(ImDrawList* draw,ImVec2 top,float scale){
 const float size=34*scale;
 draw->AddRectFilled(top,ImVec2(top.x+size,top.y+size),
  ImGui::GetColorU32(ControlFill(Accent(.13f),.84f)),10*scale);
 return ImVec2(top.x+size*.5f,top.y+size*.5f);
}

inline bool Parse(const char* raw,Appearance& result){
 std::stringstream input(raw);
 std::string field[14],value;
 int count=0;
 while(std::getline(input,value,',')){
  if(count==14)return false;
  field[count++]=value;
 }
 if((count!=8&&count!=11&&count!=14)||input.str().back()==',')return false;
 if((field[0]!="top"&&field[0]!="right"&&field[0]!="bottom")||
    (field[1]!="acrylic"&&field[1]!="tint"&&field[1]!="solid"))return false;
 auto parseColor=[](const std::string& text,ImVec4& color){
  if(text.size()!=7||text[0]!='#'||text.find_first_not_of("0123456789abcdefABCDEF",1)!=std::string::npos)return false;
  const auto value=std::stoul(text.substr(1),nullptr,16);
  color=ImVec4(((value>>16)&255)/255.f,((value>>8)&255)/255.f,(value&255)/255.f,1);
  return true;
 };
 auto parseNumber=[](const std::string& text,int max,float& value){
  if(text.empty()||text.size()>3||text.find_first_not_of("0123456789")!=std::string::npos)return false;
  const int parsed=std::stoi(text);
  if(parsed>max)return false;
  value=static_cast<float>(parsed);
  return true;
 };
 Appearance next;
 if(!parseColor(field[2],next.surface)||!parseColor(field[3],next.text)||!parseColor(field[4],next.accent)||
    !parseNumber(field[5],100,next.opacity)||!parseNumber(field[6],24,next.blur)||!parseNumber(field[7],100,next.dim))return false;
 if(count>=11){
  float scale=0,width=0,rounding=0;
  if(!parseNumber(field[8],125,scale)||!parseNumber(field[9],520,width)||!parseNumber(field[10],28,rounding)||
     (scale&&scale<75)||(width&&width<350)||(rounding&&rounding<4))return false;
  if(scale)next.scale=scale/100;
  if(width)next.width=width;
  if(rounding)next.rounding=rounding;
 }
 if(count==14){
  float opacity=0,hideWelcome=0,miniPlayer=0;
  if(!parseNumber(field[11],100,opacity)||(opacity&&opacity<25)||
     !parseNumber(field[12],1,hideWelcome)||!parseNumber(field[13],3,miniPlayer))return false;
  if(opacity)next.controlOpacity=opacity/100;
  next.hideWelcome=hideWelcome!=0;
  next.miniPlayer=static_cast<int>(miniPlayer);
 }
 next.vertical=field[0]=="right";
 next.bottom=field[0]=="bottom";
 next.acrylic=field[1]=="acrylic";
 next.opacity=field[1]=="solid"?1.f:next.opacity/100;
 next.dim/=100;
 result=next;
 return true;
}

inline void Load(){
 char raw[160]{};
 const DWORD length=GetEnvironmentVariableA("SINTET_OVERLAY_APPEARANCE",raw,sizeof(raw));
 if(length&&length<sizeof(raw))Parse(raw,style);
}
}
