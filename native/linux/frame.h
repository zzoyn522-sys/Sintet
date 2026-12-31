#pragma once
#include <epoxy/gl.h>
#define GLFW_INCLUDE_NONE
#include <GLFW/glfw3.h>
#include <dlfcn.h>
namespace SintetPreviewScene {
struct Scene { GLuint texture=0; unsigned width=0,height=0; };
Scene Load(unsigned maxWidth=0,int id=101);
}
constexpr int SintetMarkWidth=80,SintetMarkHeight=70;
unsigned SintetProfileSpectrum(unsigned*,unsigned);
