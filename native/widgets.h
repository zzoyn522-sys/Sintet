#pragma once

#include <cstdint>

struct ImFont;
struct ImDrawList;
struct ImVec2;
namespace SintetSocial {struct State;}
namespace SintetWidgets {
void LoadPreferences();
void ResetPreview();
bool GhostMode();
bool NetworkPinned();
bool MiniPlayerPinned();
void SetMiniPlayerPinned(bool enabled,bool persist=true);
bool PillEnabled();
void SetPillEnabled(bool enabled);
enum class PingSource { Automatic, Server, P2P };
PingSource PillPingSource();
void SetPillPingSource(PingSource source);
float PillClearance(float scale,float panelRight);
void TogglePerformance();
void ReleaseGraphics();
using DrawAvatar = void (*)(ImDrawList*,ImVec2,float,bool);
void Draw(bool overlayOpen,bool dockMixer,float scale,float sceneDim,ImFont* headingFont,const SintetSocial::State& network,
          const char* renderer,std::uint64_t gameSeconds,DrawAvatar avatar);
}
