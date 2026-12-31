// HTTP/1.0 keeps the Go loopback server from using chunked framing.
Json request(bool action,const std::wstring& path,const std::string& body="",size_t limit=256*1024){
 const Json failed={{"error",OverlayText("Связь с лаунчером недоступна")}};
 const std::string url=utf8(path);
 if(url.empty()||url.front()!='/'||url.find_first_of("\r\n ")!=std::string::npos)return failed;
 struct Socket {int fd; ~Socket(){if(fd>=0)::close(fd);}} s{socket(AF_INET,SOCK_STREAM|SOCK_CLOEXEC,0)};
 if(s.fd<0)return failed;
 timeval timeout{1,0};
 setsockopt(s.fd,SOL_SOCKET,SO_SNDTIMEO,&timeout,sizeof(timeout));
 sockaddr_in addr{};
 addr.sin_family=AF_INET;addr.sin_port=htons(port);addr.sin_addr.s_addr=htonl(INADDR_LOOPBACK);
 if(connect(s.fd,(sockaddr*)&addr,sizeof(addr)))return failed;
 auto data=std::string(body.empty()?"GET ":"POST ")+url+" HTTP/1.0\r\nHost: 127.0.0.1:"+std::to_string(port)+
  "\r\nAuthorization: Bearer "+utf8(authorization)+"\r\nContent-Type: application/json\r\nContent-Length: "+std::to_string(body.size())+"\r\n\r\n"+body;
 for(size_t i=0;i<data.size();){
  auto n=send(s.fd,data.data()+i,data.size()-i,MSG_NOSIGNAL);
  if(n<=0)return failed;
  i+=n;
 }
 data.clear();
 auto deadline=GetTickCount64()+(action?(body.empty()?3500:110000):1500);
 while(!stopping&&GetTickCount64()<deadline&&data.size()<=limit+8192){
  pollfd p{s.fd,POLLIN,0};
  int ready=::poll(&p,1,150);
  if(!ready)continue;
  if(ready<0)return failed;
  char buf[8192];
  auto n=recv(s.fd,buf,sizeof(buf),0);
  if(n<0)return failed;
  if(!n){
   auto pos=data.find("\r\n\r\n");
   if(pos==std::string::npos||pos>8192||data.size()-pos-4>limit)return failed;
   auto result=Json::parse(data.substr(pos+4),nullptr,false);
   return result.is_object()?result:failed;
  }
  data.append(buf,n);
 }
 return failed;
}
