#pragma once

#include <array>
#include <filesystem>
#include <fstream>
#include <string>
#include <vector>

namespace SintetOverlayMods {
struct Mod {
 bool enabled;
 std::string name,version,authors,loader,file,description;
 std::string icon;
 unsigned int texture=0;
};

struct Catalog {
 std::vector<Mod> mods;
 bool ready=false,failed=false,truncated=false;
};

inline Catalog Read(const std::filesystem::path& path){
 std::ifstream input(path,std::ios::binary|std::ios::ate);
 if(!input)return {};
 Catalog catalog;
 catalog.ready=true;
 const auto length=input.tellg();
 if(length<=0||length>8*1024*1024){catalog.failed=true;return catalog;}
 input.seekg(0);
 std::string line;
 if(!std::getline(input,line)||line!="mods-v1"){catalog.failed=true;return catalog;}
 while(std::getline(input,line)){
  if(line=="more"){catalog.truncated=true;break;}
  std::array<std::string,8> fields;
  size_t start=0;
  for(auto& field:fields){
   if(start==std::string::npos)break;
   const size_t end=line.find('\t',start);
   field=line.substr(start,end==std::string::npos?end:end-start);
   start=end==std::string::npos?end:end+1;
  }
  if((fields[0]!="1"&&fields[0]!="0")||fields[1].empty()||fields[5].empty())continue;
  catalog.mods.push_back({fields[0]=="1",fields[1],fields[2],fields[3],fields[4],fields[5],fields[6],fields[7]});
 }
 return catalog;
}
}
