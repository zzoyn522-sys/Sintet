#pragma once
#include <algorithm>
#include <chrono>
#include <codecvt>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <ctime>
#include <cwctype>
#include <filesystem>
#include <fstream>
#include <locale>
#include <string>
#include <thread>
#include <unistd.h>
#include <arpa/inet.h>
#include <sys/socket.h>
#include <poll.h>

using DWORD = unsigned int;
using UINT = unsigned int;
using ULONGLONG = unsigned long long;
using BYTE = unsigned char;
using HWND = void*;
#define WINAPI
constexpr int VK_TAB=9, MOD_SHIFT=4, WHEEL_DELTA=120;
struct SYSTEMTIME { int wHour,wMinute,wSecond; };
inline ULONGLONG GetTickCount64(){
 using namespace std::chrono;
 return duration_cast<milliseconds>(steady_clock::now().time_since_epoch()).count();
}
inline void Sleep(unsigned ms){ std::this_thread::sleep_for(std::chrono::milliseconds(ms)); }
inline std::wstring wide(const std::string& s){
 try{return std::wstring_convert<std::codecvt_utf8<wchar_t>>().from_bytes(s);}catch(...){return {};}
}
inline std::string utf8(const std::wstring& s){
 try{return std::wstring_convert<std::codecvt_utf8<wchar_t>>().to_bytes(s);}catch(...){return {};}
}
inline std::string linuxEnv(const wchar_t* key){
 const char* v=std::getenv(utf8(key).c_str());
 return v?v:"";
}
template<class T> inline DWORD envCopy(const std::basic_string<T>& v,T* out,size_t n){
 if(n<=v.size())return v.size()+1;
 std::copy_n(v.c_str(),v.size()+1,out);
 return v.size();
}
inline DWORD GetEnvironmentVariableA(const char* k,char* out,size_t n){
 const char* v=std::getenv(k);
 return envCopy(std::string(v?v:""),out,n);
}
inline DWORD GetEnvironmentVariableW(const wchar_t* k,wchar_t* out,size_t n){
 return envCopy(wide(linuxEnv(k)),out,n);
}
template<size_t N,class... Args> inline int sprintf_s(char (&s)[N],const char* fmt,Args... args){
 return std::snprintf(s,N,fmt,args...);
}
