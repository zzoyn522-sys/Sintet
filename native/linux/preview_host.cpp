// This helper is a separate process: WebKit and the preview never share a GL context.
extern "C" int SintetLinuxOverlayPreviewMain();
int main() { return SintetLinuxOverlayPreviewMain(); }
