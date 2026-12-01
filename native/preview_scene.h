#pragma once

#include <gl/GL.h>
#include <wincodec.h>
#include <wrl/client.h>
#include <algorithm>
#include <vector>

namespace SintetPreviewScene {
struct Scene {
 GLuint texture=0;
 UINT width=0,height=0;
};

inline Scene loadTexture(BYTE* data,DWORD size,UINT maxWidth){
 using Microsoft::WRL::ComPtr;
 ComPtr<IWICImagingFactory> factory;
 ComPtr<IWICStream> stream;
 ComPtr<IWICBitmapDecoder> decoder;
 ComPtr<IWICBitmapFrameDecode> frame;
 ComPtr<IWICFormatConverter> converter;
 Scene scene;
 if(FAILED(CoCreateInstance(CLSID_WICImagingFactory,nullptr,CLSCTX_INPROC_SERVER,IID_PPV_ARGS(&factory)))||
    FAILED(factory->CreateStream(&stream))||
    FAILED(stream->InitializeFromMemory(data,size))||
    FAILED(factory->CreateDecoderFromStream(stream.Get(),nullptr,WICDecodeMetadataCacheOnDemand,&decoder))||
    FAILED(decoder->GetFrame(0,&frame))||FAILED(frame->GetSize(&scene.width,&scene.height))||
    !scene.width||!scene.height||scene.width>4096||scene.height>4096)return {};
 ComPtr<IWICBitmapScaler> scaler;
 IWICBitmapSource* source=frame.Get();
 if(maxWidth&&scene.width>maxWidth){
  scene.height=std::max(1u,scene.height*maxWidth/scene.width);
  scene.width=maxWidth;
  if(FAILED(factory->CreateBitmapScaler(&scaler))||
     FAILED(scaler->Initialize(source,scene.width,scene.height,WICBitmapInterpolationModeFant)))return {};
  source=scaler.Get();
 }
 if(FAILED(factory->CreateFormatConverter(&converter))||
    FAILED(converter->Initialize(source,GUID_WICPixelFormat32bppRGBA,WICBitmapDitherTypeNone,nullptr,0,WICBitmapPaletteTypeCustom)))return {};
 std::vector<BYTE> rgba(scene.width*scene.height*4);
 if(FAILED(converter->CopyPixels(nullptr,scene.width*4,static_cast<UINT>(rgba.size()),rgba.data())))return {};
 GLint previousTexture=0,previousRowLength=0,previousSkipRows=0,previousSkipPixels=0,previousAlignment=0;
 glGetIntegerv(GL_TEXTURE_BINDING_2D,&previousTexture);
 glGetIntegerv(GL_UNPACK_ROW_LENGTH,&previousRowLength);
 glGetIntegerv(GL_UNPACK_SKIP_ROWS,&previousSkipRows);
 glGetIntegerv(GL_UNPACK_SKIP_PIXELS,&previousSkipPixels);
 glGetIntegerv(GL_UNPACK_ALIGNMENT,&previousAlignment);
 glGenTextures(1,&scene.texture);
 if(!scene.texture)return {};
 glBindTexture(GL_TEXTURE_2D,scene.texture);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MIN_FILTER,GL_LINEAR);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MAG_FILTER,GL_LINEAR);
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_S,0x812F); // GL_CLAMP_TO_EDGE
 glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_T,0x812F);
 glPixelStorei(GL_UNPACK_ROW_LENGTH,0);
 glPixelStorei(GL_UNPACK_SKIP_ROWS,0);
 glPixelStorei(GL_UNPACK_SKIP_PIXELS,0);
 glPixelStorei(GL_UNPACK_ALIGNMENT,4);
 glTexImage2D(GL_TEXTURE_2D,0,GL_RGBA,scene.width,scene.height,0,GL_RGBA,GL_UNSIGNED_BYTE,rgba.data());
 glPixelStorei(GL_UNPACK_ROW_LENGTH,previousRowLength);
 glPixelStorei(GL_UNPACK_SKIP_ROWS,previousSkipRows);
 glPixelStorei(GL_UNPACK_SKIP_PIXELS,previousSkipPixels);
 glPixelStorei(GL_UNPACK_ALIGNMENT,previousAlignment);
 GLint uploadedWidth=0;
 glGetTexLevelParameteriv(GL_TEXTURE_2D,0,GL_TEXTURE_WIDTH,&uploadedWidth);
 glBindTexture(GL_TEXTURE_2D,previousTexture);
 if(uploadedWidth!=static_cast<GLint>(scene.width)){glDeleteTextures(1,&scene.texture);return {};}
 return scene;
}

inline Scene Load(UINT maxWidth=0,WORD resourceID=101){
 HMODULE module=nullptr;
 if(!GetModuleHandleExW(GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS|GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT,
    reinterpret_cast<LPCWSTR>(&Load),&module))return {};
 const auto resource=FindResourceW(module,MAKEINTRESOURCEW(resourceID),RT_RCDATA);
 if(!resource)return {};
 const auto data=static_cast<BYTE*>(LockResource(LoadResource(module,resource)));
 if(!data)return {};
 const HRESULT com=CoInitializeEx(nullptr,COINIT_MULTITHREADED);
 if(FAILED(com)&&com!=RPC_E_CHANGED_MODE)return {};
 const auto scene=loadTexture(data,SizeofResource(module,resource),maxWidth);
 if(SUCCEEDED(com))CoUninitialize();
 return scene;
}

inline bool Draw(const Scene& scene,int width,int height){
 if(!scene.texture)return false;
 const float ratio=(static_cast<float>(width)/height)/(static_cast<float>(scene.width)/scene.height);
 const float u=(1.f-std::min(1.f,ratio))*.5f;
 const float v=(1.f-std::min(1.f,1.f/ratio))*.5f;
 glEnable(GL_TEXTURE_2D);
 glBindTexture(GL_TEXTURE_2D,scene.texture);
 glColor4f(1,1,1,1);
 glBegin(GL_QUADS);
 glTexCoord2f(u,v);glVertex2f(-1,1);
 glTexCoord2f(1-u,v);glVertex2f(1,1);
 glTexCoord2f(1-u,1-v);glVertex2f(1,-1);
 glTexCoord2f(u,1-v);glVertex2f(-1,-1);
 glEnd();
 glBindTexture(GL_TEXTURE_2D,0);
 glDisable(GL_TEXTURE_2D);
 return true;
}
}
