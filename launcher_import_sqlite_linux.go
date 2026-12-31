//go:build linux && cgo

package main

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>
#include <stdint.h>

typedef struct sqlite3 sqlite3;
typedef struct sqlite3_stmt sqlite3_stmt;
typedef struct {
 void *module;
 sqlite3 *db;
 int (*open_v2)(const char*,sqlite3**,int,const char*);
 int (*close)(sqlite3*);
 int (*prepare)(sqlite3*,const char*,int,sqlite3_stmt**,const char**);
 int (*step)(sqlite3_stmt*);
 int (*finalize)(sqlite3_stmt*);
 const unsigned char *(*text)(sqlite3_stmt*,int);
 int (*bytes)(sqlite3_stmt*,int);
 int (*timeout)(sqlite3*,int);
 int (*limit)(sqlite3*,int,int);
 void (*progress)(sqlite3*,int,int(*)(void*),void*);
 unsigned int ticks;
} imp_db;

static int imp_budget(void *arg){ return ++((imp_db*)arg)->ticks>2000; }
static void imp_close(imp_db *s){
 if(!s)return;
 if(s->db && s->close)s->close(s->db);
 if(s->module)dlclose(s->module);
 free(s);
}
static imp_db *imp_open(const char *uri){
 imp_db *s=calloc(1,sizeof(*s));
 if(!s)return NULL;
 s->module=dlopen("libsqlite3.so.0", RTLD_NOW|RTLD_LOCAL);
 if(!s->module)goto fail;
 #define IMP_SYM(member,name) if(!(s->member=dlsym(s->module,name)))goto fail;
 IMP_SYM(open_v2,"sqlite3_open_v2")
 IMP_SYM(close,"sqlite3_close")
 IMP_SYM(prepare,"sqlite3_prepare_v2")
 IMP_SYM(step,"sqlite3_step")
 IMP_SYM(finalize,"sqlite3_finalize")
 IMP_SYM(text,"sqlite3_column_text")
 IMP_SYM(bytes,"sqlite3_column_bytes")
 IMP_SYM(timeout,"sqlite3_busy_timeout")
 IMP_SYM(limit,"sqlite3_limit")
 IMP_SYM(progress,"sqlite3_progress_handler")
 #undef IMP_SYM
 // READONLY | URI | NOFOLLOW. No CREATE, READWRITE or load-extension.
 if(s->open_v2(uri,&s->db,0x01000041,NULL)!=0)goto fail;
 s->timeout(s->db,125);
 s->limit(s->db,0,1024*1024); // SQLITE_LIMIT_LENGTH
 s->progress(s->db,1000,imp_budget,s);
 return s;
 fail: imp_close(s);return NULL;
}
static sqlite3_stmt *imp_stmt(imp_db *s,const char *query){
 sqlite3_stmt *st=NULL;s->ticks=0;
 if(s->prepare(s->db,query,-1,&st,NULL)!=0) {if(st)s->finalize(st);return NULL;}
 return st;
}
static int imp_step(imp_db *s, sqlite3_stmt *st){return s->step(st);}
static void imp_end(imp_db *s, sqlite3_stmt *st){s->finalize(st);}
static const char *imp_text(imp_db *s,sqlite3_stmt *st,int col,int *n){
 const char *v=(const char*)s->text(st,col);
 *n=v?s->bytes(st,col):0;return v;
}
*/
import "C"
import (
	"net/url"
	"os"
	"unsafe"
)

type importDatabase struct{ h *C.imp_db }

func openImportDatabase(path string) (importDatabase, bool) {
	// Never create WAL sidecars in another launcher's profile. A fully
	// checkpointed DB can be read immutably. For active WAL files, use SQLite's
	// ordinary read-only snapshot only when both existing sidecars are regular.
	uri := url.URL{Scheme: "file", Path: path}
	if st, err := os.Lstat(path + "-wal"); err == nil && st.Size() > 0 {
		if !regularImportFile(path+"-wal") || !regularImportFile(path+"-shm") {
			return importDatabase{}, false
		}
		uri.RawQuery = "mode=ro"
	} else if err == nil || os.IsNotExist(err) {
		uri.RawQuery = "mode=ro&immutable=1"
	} else {
		return importDatabase{}, false
	}
	name := C.CString(uri.String())
	defer C.free(unsafe.Pointer(name))
	h := C.imp_open(name)
	return importDatabase{h}, h != nil
}
func (db importDatabase) close() { C.imp_close(db.h) }
func (db importDatabase) rows(query string, columns, limit int) [][]string {
	q := C.CString(query)
	defer C.free(unsafe.Pointer(q))
	st := C.imp_stmt(db.h, q)
	if st == nil {
		return nil
	}
	defer C.imp_end(db.h, st)
	var out [][]string
	for len(out) < limit && C.imp_step(db.h, st) == 100 {
		row := make([]string, columns)
		for i := range row {
			var n C.int
			s := C.imp_text(db.h, st, C.int(i), &n)
			if s != nil && n > 0 && n <= 32768 {
				row[i] = C.GoStringN(s, n)
			}
		}
		out = append(out, row)
	}
	return out
}
