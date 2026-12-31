package sintet.bridge;

import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.util.Map;
import java.util.UUID;

/** Reads the local player's latency from the active client connection. */
final class ServerLatency {
 static final String LISTENER="net.minecraft.client.multiplayer.ClientPacketListener";
 static final String PLAYER_INFO="net.minecraft.client.multiplayer.PlayerInfo";
 private static final String CLIENT="net.minecraft.client.Minecraft";
 private static final String ENTITY="net.minecraft.world.entity.Entity";
 private static final Class<?>[] NO_ARGUMENTS={};
 private static final Class<?>[] UUID_ARGUMENT={UUID.class};
 private Class<?> gameType,listenerType,playerType,infoType;
 private Field player;
 private Method connection,playerInfo,uuid,latency;

 int read(Object game,Map<String,String> mappings)throws ReflectiveOperationException{
  if(gameType!=game.getClass()){
   gameType=game.getClass();
   player=VoicePose.playerField(gameType,mappings);
   connection=method(gameType,NO_ARGUMENTS,mappings.get(CLIENT+"#getConnection()"),
     "getConnection","getNetworkHandler","m_91403_","method_1562","getNetHandler","func_147114_u");
  }
  if(player==null||connection==null)return -1;
  Object self=player.get(game),listener=connection.invoke(game);
  if(self==null||listener==null)return -1;
  if(playerType!=self.getClass()){
   playerType=self.getClass();
   uuid=method(playerType,NO_ARGUMENTS,mappings.get(ENTITY+"#getUUID()"),
     "getUUID","getUuid","m_20148_","method_5667","getUniqueID","func_110124_au");
  }
  if(listenerType!=listener.getClass()){
   listenerType=listener.getClass();
   playerInfo=method(listenerType,UUID_ARGUMENT,mappings.get(LISTENER+"#getPlayerInfo(java.util.UUID)"),
     "getPlayerInfo","getPlayerListEntry","m_104949_","method_2871","func_175102_a");
  }
  if(uuid==null||playerInfo==null)return -1;
  Object id=uuid.invoke(self);
  if(!(id instanceof UUID))return -1;
  Object info=playerInfo.invoke(listener,id);
  if(info==null)return -1;
  if(infoType!=info.getClass()){
   infoType=info.getClass();
   latency=method(infoType,NO_ARGUMENTS,mappings.get(PLAYER_INFO+"#getLatency()"),
     "getLatency","m_105330_","method_2959","getResponseTime","func_178853_c");
  }
  if(latency==null||latency.getReturnType()!=int.class)return -1;
  int value=(Integer)latency.invoke(info);
  return value>=0&&value<=60000?value:-1;
 }

 private static Method method(Class<?> type,Class<?>[] parameters,String... names){
  for(String name:names){
   if(name==null)continue;
   try{return type.getMethod(name,parameters);}
   catch(NoSuchMethodException ignored){}
  }
  return null;
 }
}
