//go:build cgo

package identity

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>
#include <string.h>

// Use the same untyped attributes as secret-tool. Keep libsecret optional
// at startup, so the user can still open the launcher without a keyring.
static int keyring(const char *id, char *value, int store) {
 static void *lib;
 if (!lib) lib=dlopen("libsecret-1.so.0", RTLD_NOW|RTLD_LOCAL);
 if (!lib) return -1;
 void *(*make)(void*,void*)=dlsym(lib,"g_hash_table_new");
 int (*put)(void*,void*,void*)=dlsym(lib,"g_hash_table_insert");
 void (*drop)(void*)=dlsym(lib,"g_hash_table_unref");
 int (*save)(void*,void*,const char*,const char*,const char*,void*,void*)=dlsym(lib,"secret_password_storev_sync");
 char *(*lookup)(void*,void*,void*,void*)=dlsym(lib,"secret_password_lookupv_sync");
 void (*release)(char*)=dlsym(lib,"secret_password_free");
 void *hash=dlsym(lib,"g_str_hash"), *equal=dlsym(lib,"g_str_equal");
 if (!make||!put||!drop||!save||!lookup||!release||!hash||!equal) return -1;
 void *attrs=make(hash,equal);
 put(attrs,"application","sintet");
 put(attrs,"key-id",(void*)id);
 int ok=0;
 if(store)ok=save(NULL,attrs,"default","Sintet ID",value,NULL,NULL);
 else {
  char *found=lookup(NULL,attrs,NULL,NULL);
  if(found&&strlen(found)==64){memcpy(value,found,64);ok=1;}
  if(found)release(found);
 }
 drop(attrs);
 return ok;
}
*/
import "C"
import "unsafe"

// sessionCipher serializes access via keyMu.
func systemKey(id, value string) (string, error) {
	name := C.CString(id)
	defer C.free(unsafe.Pointer(name))
	var data [65]byte
	store := 0
	if value != "" {
		copy(data[:], value)
		store = 1
	}
	switch C.keyring(name, (*C.char)(unsafe.Pointer(&data[0])), C.int(store)) {
	case -1:
		return secretToolKey(id, value)
	case 0:
		return "", errKeyringLocked
	}
	return string(data[:64]), nil
}
