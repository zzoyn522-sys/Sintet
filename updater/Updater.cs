using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Net;
using System.Reflection;
using System.Security.Cryptography;
using System.Text;
using System.Threading.Tasks;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Markup;
using System.Windows.Media;
using System.Windows.Media.Animation;
using System.Windows.Media.Imaging;

namespace SintetUpdater {
 public static class Entry {
  [STAThread] public static int Main(string[] args) {
   try {
    if((args.Length<4||args.Length>8)||args[0]!="--update")return 2;
    SetupLanguage.Preference=args.Length>=7?args[6]:null;
    var application=new Application();
    application.Run(new UpdateWindow(args[1],args[2],args[3],args.Length>=5?args[4]:null,args.Length>=6?args[5]:null,args.Length==8?args[7]:null).Window);
    return 0;
   } catch(Exception error) {
    MessageBox.Show(error.Message,"Sintet",MessageBoxButton.OK,MessageBoxImage.Information);
    return 1;
   }
  }
 }

 public sealed class UpdateWindow {
  const string ManifestUrl="https://sintet-updates.zzoyn522.workers.dev/stable/latest.json";
  const string BetaManifestUrl="https://sintet-updates.zzoyn522.workers.dev/beta/latest.json";
  const string OfficialManifestUrl="https://sintet-updates.zzoyn522.workers.dev/stable/official.json";
  readonly string target,currentVersion;
  readonly string channel,confirmedScopedManifest;
  readonly int parentPid;
  public readonly Window Window;
  readonly TextBlock status,version,bytes;
  readonly Border track,fill;
  bool finished;

  public UpdateWindow(string executable,string versionText,string pidText,string scopedManifest=null,string displayVersion=null)
   :this(executable,versionText,pidText,scopedManifest,displayVersion,null){}

  public UpdateWindow(string executable,string versionText,string pidText,string scopedManifest,string displayVersion,string selected) {
   bool confirmedScoped=selected=="--confirmed-scoped-test"&&!String.IsNullOrEmpty(scopedManifest);
   confirmedScopedManifest=confirmedScoped?scopedManifest:null;
   channel=selected=="--channel=beta"?"beta":selected=="--channel=test"||confirmedScoped?"test":"stable";
   string running=displayVersion!=null&&displayVersion.EndsWith(" TEST",StringComparison.Ordinal)?"test":
    displayVersion!=null&&displayVersion.EndsWith(" BETA",StringComparison.Ordinal)?"beta":"stable";
   if(!confirmedScoped&&running!=channel)throw new ArgumentException("Prelaunch updater cannot switch release channels.");
   target=Path.GetFullPath(executable);currentVersion=versionText;int parsedPid;int.TryParse(pidText,out parsedPid);parentPid=parsedPid;
   using(var input=Resource("view"))Window=(Window)XamlReader.Load(input);
   SetupLanguage.Apply(Window);
   using(var input=Resource("image")){var image=new BitmapImage();image.BeginInit();image.CacheOption=BitmapCacheOption.OnLoad;image.StreamSource=input;image.EndInit();image.Freeze();Window.Icon=image;}
   status=Get<TextBlock>("StatusText");version=Get<TextBlock>("VersionText");bytes=Get<TextBlock>("BytesText");track=Get<Border>("ProgressTrack");fill=Get<Border>("ProgressFill");
   version.Text="v"+(String.IsNullOrEmpty(displayVersion)?currentVersion:displayVersion);
   Window.Closing+=delegate(object sender,System.ComponentModel.CancelEventArgs e){if(!finished)e.Cancel=true;};
   Window.Loaded+=delegate{AnimateIndeterminate();Begin();};
  }

  T Get<T>(string name) where T:class { return (T)Window.FindName(name); }
  static Stream Resource(string name){var stream=Assembly.GetExecutingAssembly().GetManifestResourceStream(name);if(stream==null)throw new IOException(SetupLanguage.T("Не найден компонент обновления Sintet."));return stream;}
  void AnimateIndeterminate(){
   if(!SystemParameters.ClientAreaAnimation)return;
   var animation=new DoubleAnimation(32,94,TimeSpan.FromMilliseconds(850)){AutoReverse=true,RepeatBehavior=RepeatBehavior.Forever,EasingFunction=new CubicEase{EasingMode=EasingMode.EaseInOut}};
   fill.BeginAnimation(FrameworkElement.WidthProperty,animation);
  }
  void SetProgress(int percent,string text){
   DispatcherUpdate(delegate{
    fill.BeginAnimation(FrameworkElement.WidthProperty,null);fill.Width=Math.Max(2,track.ActualWidth*Math.Max(0,Math.Min(100,percent))/100.0);
    status.Text=SetupLanguage.T("Скачиваем Sintet");bytes.Text=text;
   });
  }
  void DispatcherUpdate(Action action){Window.Dispatcher.BeginInvoke(action);}
  async void Begin(){
   try{
    await Task.Run(delegate{WaitForParent();});
    var release=await Task.Run(delegate{return FetchUpdate();});
    if(release==null){status.Text=SetupLanguage.T("Sintet актуален");await Task.Delay(420);StartCurrent(false);return;}
    status.Text=SetupLanguage.T("Проверяем обновление");version.Text="v"+release.DisplayVersion;fill.BeginAnimation(FrameworkElement.WidthProperty,null);fill.Width=track.ActualWidth*.96;
    await Task.Run(delegate{Apply(release);});
    status.Text=SetupLanguage.T("Готово");bytes.Text="";await Task.Delay(180);StartCurrent(true);
   }catch(Exception){
    status.Text=SetupLanguage.T("Продолжаем без обновления");bytes.Text="";Task.Delay(650).Wait();StartCurrent(false);
   }
  }
  void WaitForParent(){if(parentPid<=0)return;try{using(var parent=Process.GetProcessById(parentPid))parent.WaitForExit(15000);}catch{} }
  sealed class Release { public string Version,DisplayVersion,Url,Sha256,Manifest;public long Size;public string DownloadPath; }
  string AccountManifest(){
   string path=Path.Combine(Path.GetTempPath(),"Sintet-scoped-offer-"+Guid.NewGuid().ToString("N")+".json");
   try{
    using(var process=Process.Start(new ProcessStartInfo(target,"--sintet-scoped-offer \""+path+"\""){UseShellExecute=false,CreateNoWindow=true,WindowStyle=ProcessWindowStyle.Hidden})){
     if(process==null)return null;
     if(!process.WaitForExit(15000)){try{process.Kill();}catch{}return null;}
     if(process.ExitCode!=0||!File.Exists(path)||new FileInfo(path).Length>65536)return null;
     return File.ReadAllText(path,Encoding.UTF8);
    }
   }catch{return null;}finally{try{if(File.Exists(path))File.Delete(path);}catch{}}
  }
  string FetchManifest(string address){
   var request=(HttpWebRequest)WebRequest.Create(address);request.Method="GET";request.AllowAutoRedirect=false;request.Timeout=12000;request.ReadWriteTimeout=20000;request.UserAgent="Sintet-Updater/"+currentVersion;
   using(var response=(HttpWebResponse)request.GetResponse()){
    if(response.ContentLength>65536)throw new IOException(SetupLanguage.T("Манифест обновлений слишком большой."));
    using(var input=response.GetResponseStream())using(var reader=new StreamReader(input))return reader.ReadToEnd();
   }
  }
  Release FetchUpdate(){
   string manifest;
   if(confirmedScopedManifest!=null){
    var file=new FileInfo(confirmedScopedManifest);
    if(!file.Exists||file.Length>65536)throw new IOException("Invalid scoped TEST manifest.");
    manifest=File.ReadAllText(confirmedScopedManifest,Encoding.UTF8);
   }else if(channel=="test"){
    manifest=AccountManifest();if(String.IsNullOrEmpty(manifest))return null;
   }else if(channel=="beta"){
    manifest=FetchManifest(BetaManifestUrl);
   }else{
    try{manifest=FetchManifest(ManifestUrl);}catch(WebException){manifest=FetchManifest(OfficialManifestUrl);}
   }
   var serializer=new System.Web.Script.Serialization.JavaScriptSerializer();var envelope=serializer.Deserialize<Dictionary<string,object>>(manifest);
   byte[] raw=Convert.FromBase64String(Convert.ToString(envelope["payload"]));var payload=serializer.Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(raw));
   bool test=payload.ContainsKey("channel")&&Convert.ToString(payload["channel"])=="test";
   bool beta=Sintet.ReleaseLabel.IsBeta(payload);
   string rawChannel=payload.ContainsKey("channel")?Convert.ToString(payload["channel"]):"";
   if((rawChannel!=""&&rawChannel!="test")||(test&&beta)||channel!=(test?"test":beta?"beta":"stable"))return null;
   string candidate=Convert.ToString(payload["version"]),url=Convert.ToString(payload["url"]),sha=Convert.ToString(payload["sha256"]);long size=Convert.ToInt64(payload["size"]);Version candidateVersion,current;
   if(!Version.TryParse(candidate,out candidateVersion)||!Version.TryParse(currentVersion,out current))throw new IOException(SetupLanguage.T("Версия Sintet некорректна."));
   if(candidate.StartsWith("2.",StringComparison.Ordinal)){
    string expectedLabel=Sintet.ReleaseLabel.FromManifest(payload,candidate,test,beta);
    string display=payload.ContainsKey("displayVersion")?payload["displayVersion"] as string:null;
    if(String.IsNullOrEmpty(display)||expectedLabel!=display+(test?" TEST":beta?" BETA":""))return null;
    Version logical;
    if(!Version.TryParse(display,out logical)||logical.Revision>=0||logical.Build<0||
       (test?logical.Major!=0:logical.Major!=1||logical.Minor!=1)||(!test&&logical.Build>Int32.MaxValue/2))return null;
    var lane=new Version(2,test?1:0,logical.Minor,test?logical.Build:logical.Build*2+(beta?0:1));
    if(lane!=candidateVersion)return null;
   }
   if(candidateVersion<=current)return null;
   Uri uri;if(!Uri.TryCreate(url,UriKind.Absolute,out uri)||uri.Scheme!="https"||!String.IsNullOrEmpty(uri.UserInfo)||!String.IsNullOrEmpty(uri.Query)||!String.IsNullOrEmpty(uri.Fragment)||uri.Host!="sintet-updates.zzoyn522.workers.dev"||uri.AbsolutePath!="/stable/Sintet-"+candidate+".exe"||size<1||size>350L*1024*1024||sha.Length!=64)throw new IOException(SetupLanguage.T("Манифест содержит недопустимые параметры."));
   string directory=Path.GetDirectoryName(target);string manifestPath=Path.Combine(Path.GetTempPath(),"Sintet-update-"+Guid.NewGuid().ToString("N")+".json");
   string download=Path.Combine(directory,".sintet-update-"+Guid.NewGuid().ToString("N")+".tmp");
   File.WriteAllText(manifestPath,manifest,new UTF8Encoding(false));
   try{
    var downloadRequest=(HttpWebRequest)WebRequest.Create(uri);downloadRequest.Method="GET";downloadRequest.AllowAutoRedirect=false;downloadRequest.Timeout=20000;downloadRequest.ReadWriteTimeout=120000;downloadRequest.UserAgent="Sintet-Updater/"+currentVersion;
    using(var response=(HttpWebResponse)downloadRequest.GetResponse())using(var input=response.GetResponseStream())using(var output=new FileStream(download,FileMode.CreateNew,FileAccess.Write,FileShare.None,65536,FileOptions.WriteThrough)){
     byte[] buffer=new byte[65536];long copied=0;int count;
     while((count=input.Read(buffer,0,buffer.Length))>0){copied+=count;if(copied>size||copied>350L*1024*1024)throw new IOException(SetupLanguage.T("Сборка Sintet превышает размер из манифеста."));output.Write(buffer,0,count);int percent=(int)(copied*100/size);string amount=(copied/1048576.0).ToString("0.0",CultureInfo.InvariantCulture)+" / "+(size/1048576.0).ToString("0.0",CultureInfo.InvariantCulture)+SetupLanguage.T(" МБ");SetProgress(percent,amount);}
     output.Flush(true);if(copied!=size)throw new IOException(SetupLanguage.T("Размер обновления не совпадает с манифестом."));
    }
    string label=Sintet.ReleaseLabel.FromManifest(payload,candidate,test,Sintet.ReleaseLabel.IsBeta(payload));
    return new Release{Version=candidate,DisplayVersion=label,Url=url,Sha256=sha,Size=size,Manifest=manifestPath,DownloadPath=download};
   }catch{try{if(File.Exists(download))File.Delete(download);}catch{}try{if(File.Exists(manifestPath))File.Delete(manifestPath);}catch{}throw;}
  }
  void Apply(Release release){
   string verifier=Path.Combine(Path.GetTempPath(),"Sintet-verify-"+Guid.NewGuid().ToString("N")+".exe");
   try{
    using(var input=Resource("updateVerifier"))using(var output=new FileStream(verifier,FileMode.CreateNew,FileAccess.Write,FileShare.None)){input.CopyTo(output);output.Flush(true);}
    var process=Process.Start(new ProcessStartInfo(verifier,"\""+release.Manifest+"\" \""+release.DownloadPath+"\""){UseShellExecute=false,CreateNoWindow=true,WindowStyle=ProcessWindowStyle.Hidden});
    if(process==null||!process.WaitForExit(30000)){if(process!=null)try{process.Kill();}catch{}throw new IOException(SetupLanguage.T("Проверка подписи Sintet не завершилась."));}
    if(process.ExitCode!=0)throw new IOException(SetupLanguage.T("Обновление Sintet не прошло проверку подписи."));
    string backup=target+".sintet-previous";if(File.Exists(backup))File.Delete(backup);
    if(File.Exists(target))File.Replace(release.DownloadPath,target,backup,true);else File.Move(release.DownloadPath,target);
    if(File.Exists(backup))File.Delete(backup);
   }finally{try{if(File.Exists(verifier))File.Delete(verifier);}catch{}try{if(File.Exists(release.Manifest))File.Delete(release.Manifest);}catch{}try{if(File.Exists(release.DownloadPath))File.Delete(release.DownloadPath);}catch{}}
  }
  void StartCurrent(bool updated){
   if(finished)return;finished=true;
   try{var start=new ProcessStartInfo(target,updated?"--sintet-skip-update --sintet-update-applied":"--sintet-skip-update"){UseShellExecute=true,WorkingDirectory=Path.GetDirectoryName(target)};Process.Start(start);}catch{}
   Window.Close();
  }
 }
}
