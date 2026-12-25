#pragma once
#include <memory>

namespace SintetPix {

// The caller owns the current OpenGL context and sets the viewport and target.
class Renderer {
public:
 Renderer();
 ~Renderer();
 bool initialize(bool straightAlpha=false);
 void release();
 void draw(double seconds, bool reducedMotion, float framing=1.f);
 void rotate(float dx, float dy);
 void look(float x,float y,double seconds);
 void deform(float xx,float xy,float yy);
 void react(double seconds);
 bool play(const char* name,double seconds,bool reducedMotion,bool cut=false);
 float duration(const char* name) const;
 bool moving(double seconds,bool reducedMotion) const;

private:
 struct State;
 std::unique_ptr<State> state;
};

}
