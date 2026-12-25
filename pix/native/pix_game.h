#pragma once
namespace SintetPixGame {
constexpr float framing=1.25f;
bool Start();
void Stop();
bool Available();
bool ChatOpen();
void OpenChat();
void CloseChat();
void Draw(bool editing);
}
