//go:build android

#include <jni.h>
#include <stdlib.h>
#include <errno.h>
#include <fcntl.h>
#include <pthread.h>
#include <unistd.h>
#include <netdb.h>
#include <string.h>
#include <time.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <android/multinetwork.h>
#include <android/native_window_jni.h>
#include <android/log.h>
#include <EGL/egl.h>
#include <EGL/eglext.h>
#include "_cgo_export.h"
#include "glue.h"

static JavaVM *vm;
// nativeClass is stored once what Go needs to call Java is ready, the
// VM and every method's ID: a package's init runs on a thread of its
// own as the library loads, and may call before then. What an init can
// call asks javaReady first.
static jclass nativeClass;
static jmethodID midPermitted, midAsk, midAccess, midAskAll, midUserFolder, midChooseFolder, midChooseFiles;
static jmethodID midNowPlaying, midShowKeyboard, midCaret, midBuzz, midFingers, midAwake, midInkBars, midLit, midShare, midVibrate, midExclude, midOpenLink, midTextState, midClearTextState, midGetClipboard, midSetClipboard, midFinish;
static jmethodID midHasCompass, midWatchHeading, midNoBackupDir, midRun, midEnded, midStreamEnd, midCloseStream, midOpenServed, midStopServed, midCreateDocument, midSaveFolder, midSave, midNotify, midNotifyOn, midNotifyEnd, midWatchNetwork;
static jmethodID midSetClipboardSensitive, midClearClipboardIf, midSecure;
static jmethodID midCameraStart, midCameraStop;
static jmethodID midConfirm, midCancelConfirm, midHasScreenLock;
static jmethodID midTakePhoto, midCancelPhoto;
static jmethodID midBackLeaves, midLeaveApp, midLook, midWatchLook;
static jclass audioClass;
// mediaClass is GunimMedia, which reads the media store; see gunim_media.
static jclass mediaClass;
static jmethodID midMediaCall;
static jmethodID midAudioRoute, midAudioProbe, midAudioWatch;
static jclass workClass;
static jmethodID midWorkCall;

// JNI_OnLoad runs on the thread that loads the library, which has the
// application's class loader, so it looks up the class Go calls back.
JNIEXPORT jint JNI_OnLoad(JavaVM *v, void *reserved) {
	vm = v;
	JNIEnv *env;
	if ((*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6) != JNI_OK) {
		return -1;
	}
	jclass c = (*env)->FindClass(env, "gunim/android/Native");
	if (c == NULL) {
		return -1;
	}
	midShowKeyboard = (*env)->GetStaticMethodID(env, c, "showKeyboard", "(Z)V");
	midNowPlaying = (*env)->GetStaticMethodID(env, c, "nowPlaying",
		"(ZZZLjava/lang/String;Ljava/lang/String;Ljava/lang/String;JJJ[B)V");
	midCaret = (*env)->GetStaticMethodID(env, c, "caret", "(IIII)V");
	midBuzz = (*env)->GetStaticMethodID(env, c, "buzz", "()V");
	midFingers = (*env)->GetStaticMethodID(env, c, "takeFingers", "(Z)V");
	midAwake = (*env)->GetStaticMethodID(env, c, "keepAwake", "(Z)V");
	midInkBars = (*env)->GetStaticMethodID(env, c, "inkBars", "(Z)V");
	midLit = (*env)->GetStaticMethodID(env, c, "lit", "()V");
	midShare = (*env)->GetStaticMethodID(env, c, "share", "(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;[J[JLjava/lang/String;)Z");
	midOpenServed = (*env)->GetStaticMethodID(env, c, "openServed", "(JLjava/lang/String;Ljava/lang/String;J)I");
	midStopServed = (*env)->GetStaticMethodID(env, c, "stopServed", "(J)V");
	midCreateDocument = (*env)->GetStaticMethodID(env, c, "createDocument", "(ILjava/lang/String;Ljava/lang/String;)V");
	midSaveFolder = (*env)->GetStaticMethodID(env, c, "saveFolder", "(I)V");
	midSave = (*env)->GetStaticMethodID(env, c, "save",
		"(ILjava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;");
	midLook = (*env)->GetStaticMethodID(env, c, "readLook", "()[F");
	midWatchLook = (*env)->GetStaticMethodID(env, c, "watchLook", "()V");
	midBackLeaves = (*env)->GetStaticMethodID(env, c, "backLeaves", "(Z)V");
	midLeaveApp = (*env)->GetStaticMethodID(env, c, "leaveApp", "()V");
	midNotify = (*env)->GetStaticMethodID(env, c, "notify", "([Ljava/lang/String;IIIZ[B)I");
	midNotifyOn = (*env)->GetStaticMethodID(env, c, "notifyOn", "(Ljava/lang/String;)Z");
	midNotifyEnd = (*env)->GetStaticMethodID(env, c, "notifyEnd", "(Ljava/lang/String;)V");
	midWatchNetwork = (*env)->GetStaticMethodID(env, c, "watchNetwork", "(JZ)Z");
	midConfirm = (*env)->GetStaticMethodID(env, c, "confirm", "(JLjava/lang/String;Ljava/lang/String;Z)V");
	midCancelConfirm = (*env)->GetStaticMethodID(env, c, "cancelConfirm", "(J)V");
	midHasScreenLock = (*env)->GetStaticMethodID(env, c, "hasScreenLock", "()Z");
	midTakePhoto = (*env)->GetStaticMethodID(env, c, "takePhoto", "(J)V");
	midCancelPhoto = (*env)->GetStaticMethodID(env, c, "cancelPhoto", "(J)V");
	midCameraStart = (*env)->GetStaticMethodID(env, c, "cameraStart", "(JZ)V");
	midCameraStop = (*env)->GetStaticMethodID(env, c, "cameraStop", "(J)V");
	midVibrate = (*env)->GetStaticMethodID(env, c, "vibrate", "([J)Z");
	midExclude = (*env)->GetStaticMethodID(env, c, "excludeGestures", "([I)V");
	midOpenLink = (*env)->GetStaticMethodID(env, c, "openLink", "(Ljava/lang/String;)Z");
	midHasCompass = (*env)->GetStaticMethodID(env, c, "hasCompass", "()Z");
	midWatchHeading = (*env)->GetStaticMethodID(env, c, "watchHeading", "(Z)V");
	midTextState = (*env)->GetStaticMethodID(env, c, "textState", "([CIIIIIZZZZZJ)V");
	midClearTextState = (*env)->GetStaticMethodID(env, c, "clearTextState", "()V");
	midGetClipboard = (*env)->GetStaticMethodID(env, c, "getClipboard", "()Ljava/lang/String;");
	midSetClipboard = (*env)->GetStaticMethodID(env, c, "setClipboard", "(Ljava/lang/String;)V");
	midSetClipboardSensitive = (*env)->GetStaticMethodID(env, c, "setClipboardSensitive", "(Ljava/lang/String;)Z");
	midClearClipboardIf = (*env)->GetStaticMethodID(env, c, "clearClipboardIf", "(Ljava/lang/String;)I");
	midSecure = (*env)->GetStaticMethodID(env, c, "secure", "(Z)I");
	midFinish = (*env)->GetStaticMethodID(env, c, "finish", "()V");
	midEnded = (*env)->GetStaticMethodID(env, c, "ended", "()V");
	midPermitted = (*env)->GetStaticMethodID(env, c, "permitted", "(I)Z");
	midAsk = (*env)->GetStaticMethodID(env, c, "ask", "(II)V");
	midAccess = (*env)->GetStaticMethodID(env, c, "access", "(I)I");
	midAskAll = (*env)->GetStaticMethodID(env, c, "askAll", "(II)V");
	midUserFolder = (*env)->GetStaticMethodID(env, c, "userFolder", "(I)Ljava/lang/String;");
	midNoBackupDir = (*env)->GetStaticMethodID(env, c, "noBackupDir", "()Ljava/lang/String;");
	midRun = (*env)->GetStaticMethodID(env, c, "run", "(J)Ljava/lang/String;");
	midChooseFolder = (*env)->GetStaticMethodID(env, c, "chooseFolder", "(I)V");
	midChooseFiles = (*env)->GetStaticMethodID(env, c, "chooseFiles", "(IZLjava/lang/String;Z)V");
	midStreamEnd = (*env)->GetStaticMethodID(env, c, "streamEnd", "(JZ)I");
	midCloseStream = (*env)->GetStaticMethodID(env, c, "closeStream", "(J)V");
	jclass ac = (*env)->FindClass(env, "gunim/android/GunimAudio");
	if (ac != NULL) {
		audioClass = (*env)->NewGlobalRef(env, ac);
		midAudioRoute = (*env)->GetStaticMethodID(env, ac, "route", "(I)[I");
		midAudioProbe = (*env)->GetStaticMethodID(env, ac, "probe", "(I)[I");
		midAudioWatch = (*env)->GetStaticMethodID(env, ac, "watch", "()Z");
	} else {
		(*env)->ExceptionClear(env);
	}
	jclass mc = (*env)->FindClass(env, "gunim/android/GunimMedia");
	if (mc != NULL) {
		mediaClass = (*env)->NewGlobalRef(env, mc);
		midMediaCall = (*env)->GetStaticMethodID(env, mc, "call", "(IJ[J[JJJJII)[B");
	} else {
		(*env)->ExceptionClear(env);
	}
	jclass wc = (*env)->FindClass(env, "gunim/android/GunimWork");
	if (wc != NULL) {
		workClass = (*env)->NewGlobalRef(env, wc);
		midWorkCall = (*env)->GetStaticMethodID(env, wc, "call", "(IIIJJJJ)I");
	} else {
		(*env)->ExceptionClear(env);
	}
	__atomic_store_n(&nativeClass, (jclass)(*env)->NewGlobalRef(env, c), __ATOMIC_RELEASE);
	return JNI_VERSION_1_6;
}

// javaReady reports whether Go may call Java.
static int javaReady(void) { return __atomic_load_n(&nativeClass, __ATOMIC_ACQUIRE) != NULL; }

// envGet returns the calling thread's JNIEnv, attaching the thread to
// the VM when it is a thread of Go's, and envPut detaches it again.
static JNIEnv *envGet(int *attached) {
	JNIEnv *env = NULL;
	*attached = 0;
	if ((*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6) == JNI_EDETACHED) {
		(*vm)->AttachCurrentThread(vm, &env, NULL);
		*attached = 1;
	}
	return env;
}

static void envPut(int attached) {
	if (attached) {
		(*vm)->DetachCurrentThread(vm);
	}
}

// takeString returns a copy of s, n UTF-16 units of it for the caller to
// free, or NULL for a null s. It lets go of s.
static uint16_t *takeString(JNIEnv *env, jstring s, int *n) {
	*n = 0;
	if (s == NULL) {
		return NULL;
	}
	*n = (*env)->GetStringLength(env, s);
	uint16_t *out = malloc((*n + 1) * sizeof(uint16_t));
	(*env)->GetStringRegion(env, s, 0, *n, (jchar *)out);
	(*env)->DeleteLocalRef(env, s);
	return out;
}

void gunim_show_keyboard(int show) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midShowKeyboard, (jboolean)(show != 0));
	envPut(a);
}

void gunim_now_playing(int on, int playing, int elsewhere, const uint16_t *title, int nt, const uint16_t *artist, int na,
	const uint16_t *album, int nl, long long length, long long position, long long linger, const void *art, int nart) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring jt = (*env)->NewString(env, (const jchar *)title, nt);
	jstring jr = (*env)->NewString(env, (const jchar *)artist, na);
	jstring jl = (*env)->NewString(env, (const jchar *)album, nl);
	jbyteArray ja = NULL;
	if (nart > 0) {
		ja = (*env)->NewByteArray(env, nart);
		(*env)->SetByteArrayRegion(env, ja, 0, nart, (const jbyte *)art);
	}
	(*env)->CallStaticVoidMethod(env, nativeClass, midNowPlaying, (jboolean)(on != 0), (jboolean)(playing != 0),
		(jboolean)(elsewhere != 0), jt, jr, jl, (jlong)length, (jlong)position, (jlong)linger, ja);
	(*env)->DeleteLocalRef(env, jt);
	(*env)->DeleteLocalRef(env, jr);
	(*env)->DeleteLocalRef(env, jl);
	if (ja != NULL) {
		(*env)->DeleteLocalRef(env, ja);
	}
	envPut(a);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_media(JNIEnv *env, jclass c, jint action, jlong ms) {
	goMedia(action, ms);
}

void gunim_caret(int x0, int y0, int x1, int y1) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midCaret, x0, y0, x1, y1);
	envPut(a);
}

void gunim_text_state(const uint16_t *text, int n, int start, int selA, int selB, int compA, int compB,
	int multiline, int secret, int raw, int next, int search, long long seq) {
	int a;
	JNIEnv *env = envGet(&a);
	jcharArray chars = (*env)->NewCharArray(env, n);
	(*env)->SetCharArrayRegion(env, chars, 0, n, (const jchar *)text);
	(*env)->CallStaticVoidMethod(env, nativeClass, midTextState, chars, start, selA, selB, compA, compB,
		(jboolean)(multiline != 0), (jboolean)(secret != 0), (jboolean)(raw != 0), (jboolean)(next != 0),
		(jboolean)(search != 0), (jlong)seq);
	(*env)->DeleteLocalRef(env, chars);
	envPut(a);
}

void gunim_clear_text_state(void) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midClearTextState);
	envPut(a);
}

uint16_t *gunim_get_clipboard(int *n) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring s = (jstring)(*env)->CallStaticObjectMethod(env, nativeClass, midGetClipboard);
	uint16_t *out = takeString(env, s, n);
	envPut(a);
	return out;
}

void gunim_set_clipboard(const uint16_t *s, int n) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring js = (*env)->NewString(env, (const jchar *)s, n);
	(*env)->CallStaticVoidMethod(env, nativeClass, midSetClipboard, js);
	(*env)->DeleteLocalRef(env, js);
	envPut(a);
}

int gunim_set_clipboard_sensitive(const uint16_t *s, int n) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring js = (*env)->NewString(env, (const jchar *)s, n);
	jboolean ok = (*env)->CallStaticBooleanMethod(env, nativeClass, midSetClipboardSensitive, js);
	(*env)->DeleteLocalRef(env, js);
	envPut(a);
	return ok ? 1 : 0;
}

int gunim_clear_clipboard_if(const uint16_t *s, int n) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring js = (*env)->NewString(env, (const jchar *)s, n);
	jint r = (*env)->CallStaticIntMethod(env, nativeClass, midClearClipboardIf, js);
	(*env)->DeleteLocalRef(env, js);
	envPut(a);
	return r;
}

int gunim_secure(int on) {
	int a;
	JNIEnv *env = envGet(&a);
	jint r = (*env)->CallStaticIntMethod(env, nativeClass, midSecure, on ? JNI_TRUE : JNI_FALSE);
	envPut(a);
	return r;
}

int gunim_permitted(int p) {
	int a;
	JNIEnv *env = envGet(&a);
	jboolean ok = (*env)->CallStaticBooleanMethod(env, nativeClass, midPermitted, p);
	envPut(a);
	return ok ? 1 : 0;
}

void gunim_ask(int p, int code) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midAsk, p, code);
	envPut(a);
}

// gunim_media has GunimMedia.call do what, and returns its answer in
// memory the caller frees, n bytes long, or NULL where there is none.
// longArray returns a Java array of the n longs of p, NULL where n is 0;
// *failed is set where it could not be made.
static jlongArray longArray(JNIEnv *env, const long long *p, int n, int *failed) {
	if (n <= 0) {
		return NULL;
	}
	jlongArray a = (*env)->NewLongArray(env, n);
	if (a == NULL) {
		(*env)->ExceptionClear(env);
		*failed = 1;
		return NULL;
	}
	(*env)->SetLongArrayRegion(env, a, 0, n, (const jlong *)p);
	return a;
}

unsigned char *gunim_media(int what, long long handle, const long long *albums, int nalbums, const long long *ids,
	int nids, long long a, long long b, int flags, int limit, int *n) {
	*n = 0;
	if (mediaClass == NULL || midMediaCall == NULL) {
		return NULL;
	}
	int at;
	JNIEnv *env = envGet(&at);
	int failed = 0;
	jlongArray ja = longArray(env, albums, nalbums, &failed);
	jlongArray ji = longArray(env, ids, nids, &failed);
	jbyteArray r = NULL;
	if (!failed) {
		r = (jbyteArray)(*env)->CallStaticObjectMethod(env, mediaClass, midMediaCall, (jint)what, (jlong)handle, ja, ji,
			(jlong)a, (jlong)b, (jlong)0, (jint)flags, (jint)limit);
	}
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
		r = NULL;
	}
	unsigned char *out = NULL;
	if (r != NULL) {
		jsize len = (*env)->GetArrayLength(env, r);
		out = malloc(len > 0 ? (size_t)len : 1);
		if (out != NULL) {
			(*env)->GetByteArrayRegion(env, r, 0, len, (jbyte *)out);
			*n = len;
		}
		(*env)->DeleteLocalRef(env, r);
	}
	if (ja != NULL) {
		(*env)->DeleteLocalRef(env, ja);
	}
	if (ji != NULL) {
		(*env)->DeleteLocalRef(env, ji);
	}
	envPut(at);
	return out;
}

int gunim_access(int p) {
	int a;
	JNIEnv *env = envGet(&a);
	jint r = (*env)->CallStaticIntMethod(env, nativeClass, midAccess, p);
	envPut(a);
	return r;
}

void gunim_ask_all(int mask, int code) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midAskAll, mask, code);
	envPut(a);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_answered(JNIEnv *env, jclass c, jint code, jboolean granted) {
	goAnswered(code, granted ? 1 : 0);
}

void gunim_choose_folder(int code) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midChooseFolder, code);
	envPut(a);
}

void gunim_choose_files(int code, int multiple, const uint16_t *patterns, int n, int streams) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring p = (*env)->NewString(env, (const jchar *)patterns, n);
	(*env)->CallStaticVoidMethod(env, nativeClass, midChooseFiles, code, multiple ? JNI_TRUE : JNI_FALSE, p,
		streams ? JNI_TRUE : JNI_FALSE);
	(*env)->DeleteLocalRef(env, p);
	envPut(a);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_files(JNIEnv *env, jclass c, jint code, jintArray fds, jlongArray ids, jstring names,
	jstring opens) {
	jsize n = (*env)->GetArrayLength(env, fds);
	jint *f = (*env)->GetIntArrayElements(env, fds, NULL);
	jlong *i = (*env)->GetLongArrayElements(env, ids, NULL);
	jsize nn = (*env)->GetStringLength(env, names);
	const jchar *ns = (*env)->GetStringChars(env, names, NULL);
	jsize no = (*env)->GetStringLength(env, opens);
	const jchar *os = (*env)->GetStringChars(env, opens, NULL);
	goFiles(code, (int *)f, (long long *)i, n, (uint16_t *)ns, nn, (uint16_t *)os, no);
	(*env)->ReleaseStringChars(env, opens, os);
	(*env)->ReleaseStringChars(env, names, ns);
	(*env)->ReleaseLongArrayElements(env, ids, i, JNI_ABORT);
	(*env)->ReleaseIntArrayElements(env, fds, f, JNI_ABORT);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_streams(JNIEnv *env, jclass c, jint code, jintArray fds, jlongArray ids,
	jlongArray stated, jlongArray held, jstring names, jstring types, jstring opens) {
	jsize n = (*env)->GetArrayLength(env, fds);
	jint *f = (*env)->GetIntArrayElements(env, fds, NULL);
	jlong *i = (*env)->GetLongArrayElements(env, ids, NULL);
	jlong *s = (*env)->GetLongArrayElements(env, stated, NULL);
	jlong *h = (*env)->GetLongArrayElements(env, held, NULL);
	jsize nn = (*env)->GetStringLength(env, names), nt = (*env)->GetStringLength(env, types);
	jsize no = (*env)->GetStringLength(env, opens);
	const jchar *ns = (*env)->GetStringChars(env, names, NULL), *ts = (*env)->GetStringChars(env, types, NULL);
	const jchar *os = (*env)->GetStringChars(env, opens, NULL);
	goStreams(code, n, (int *)f, (long long *)i, (long long *)s, (long long *)h, (uint16_t *)ns, nn, (uint16_t *)ts, nt,
		(uint16_t *)os, no);
	(*env)->ReleaseStringChars(env, opens, os);
	(*env)->ReleaseStringChars(env, types, ts);
	(*env)->ReleaseStringChars(env, names, ns);
	(*env)->ReleaseLongArrayElements(env, held, h, JNI_ABORT);
	(*env)->ReleaseLongArrayElements(env, stated, s, JNI_ABORT);
	(*env)->ReleaseLongArrayElements(env, ids, i, JNI_ABORT);
	(*env)->ReleaseIntArrayElements(env, fds, f, JNI_ABORT);
}

int gunim_stream_end(long long id, int wait) {
	int a;
	JNIEnv *env = envGet(&a);
	jint end = (*env)->CallStaticIntMethod(env, nativeClass, midStreamEnd, (jlong)id,
		wait ? JNI_TRUE : JNI_FALSE);
	envPut(a);
	return end;
}

void gunim_close_stream(long long id) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midCloseStream, (jlong)id);
	envPut(a);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_chosen(JNIEnv *env, jclass c, jint code, jstring path) {
	if (path == NULL) {
		goChosen(code, NULL, 0);
		return;
	}
	jsize n = (*env)->GetStringLength(env, path);
	const jchar *s = (*env)->GetStringChars(env, path, NULL);
	goChosen(code, (uint16_t *)s, n);
	(*env)->ReleaseStringChars(env, path, s);
}

uint16_t *gunim_user_folder(int f, int *n) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring s = (jstring)(*env)->CallStaticObjectMethod(env, nativeClass, midUserFolder, f);
	uint16_t *out = takeString(env, s, n);
	envPut(a);
	return out;
}

uint16_t *gunim_no_backup_dir(int *n) {
	if (!javaReady()) {
		return NULL;
	}
	int a;
	JNIEnv *env = envGet(&a);
	jstring s = (jstring)(*env)->CallStaticObjectMethod(env, nativeClass, midNoBackupDir);
	uint16_t *out = takeString(env, s, n);
	envPut(a);
	return out;
}

int gunim_env(uintptr_t h, uint16_t **thrown, int *n) {
	*thrown = NULL;
	if (!javaReady()) {
		return 0;
	}
	int a;
	JNIEnv *env = envGet(&a);
	if (env == NULL) {
		return 0;
	}
	// Java's run is under goEnv on the stack, so FindClass there looks
	// with run's class loader, the program's, and what goEnv leaves
	// behind goes as it returns.
	jstring s = (jstring)(*env)->CallStaticObjectMethod(env, nativeClass, midRun, (jlong)h);
	int ran = 1;
	if ((*env)->ExceptionCheck(env)) {
		// run could not say what was thrown, as with no memory left.
		(*env)->ExceptionClear(env);
		s = NULL;
		ran = 2;
	}
	*thrown = takeString(env, s, n);
	envPut(a);
	return ran;
}

JNIEXPORT void JNICALL Java_gunim_android_Native_go(JNIEnv *env, jclass c, jlong h, jobject context) {
	goEnv(env, (uintptr_t)context, (uintptr_t)h);
}

int gunim_bind_socket(long long network, int fd) {
	return android_setsocknetwork((net_handle_t)network, fd) == 0 ? 0 : errno;
}

int gunim_lookup(long long network, const char *host, int family, gunim_addr *out, int max, char *failed, int nfailed,
	int *kind) {
	struct addrinfo hints = {.ai_family = family, .ai_socktype = SOCK_STREAM}, *list = NULL;
	*kind = 0;
	int e = android_getaddrinfofornetwork((net_handle_t)network, host, NULL, &hints, &list);
	if (e != 0) {
		const char *why = e == EAI_SYSTEM ? strerror(errno) : gai_strerror(e);
		strncpy(failed, why, nfailed - 1);
		failed[nfailed - 1] = 0;
		*kind = e == EAI_NONAME || e == EAI_NODATA ? GUNIM_NO_NAME : e == EAI_AGAIN ? GUNIM_TRY_AGAIN : GUNIM_FAILED;
		return 0;
	}
	int n = 0;
	for (struct addrinfo *i = list; i != NULL && n < max; i = i->ai_next) {
		out[n].scope = 0;
		if (i->ai_family == AF_INET) {
			out[n].n = 4;
			memcpy(out[n].b, &((struct sockaddr_in *)i->ai_addr)->sin_addr, 4);
		} else if (i->ai_family == AF_INET6) {
			out[n].n = 16;
			memcpy(out[n].b, &((struct sockaddr_in6 *)i->ai_addr)->sin6_addr, 16);
			out[n].scope = ((struct sockaddr_in6 *)i->ai_addr)->sin6_scope_id;
		} else {
			continue;
		}
		n++;
	}
	freeaddrinfo(list);
	return n;
}

void gunim_buzz(void) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midBuzz);
	envPut(a);
}

void gunim_take_fingers(int on) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midFingers, on ? JNI_TRUE : JNI_FALSE);
	envPut(a);
}

void gunim_keep_awake(int on) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midAwake, on ? JNI_TRUE : JNI_FALSE);
	envPut(a);
}

void gunim_ink_bars(int dark) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midInkBars, dark ? JNI_TRUE : JNI_FALSE);
	envPut(a);
}

void gunim_lit(void) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midLit);
	envPut(a);
}

int gunim_share(const uint16_t *text, int nt, const uint16_t *subject, int ns, const uint16_t *paths, int np,
	const long long *ids, const long long *sizes, int n, const uint16_t *served, int nd) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring jt = (*env)->NewString(env, (const jchar *)text, nt);
	jstring js = (*env)->NewString(env, (const jchar *)subject, ns);
	jstring jp = (*env)->NewString(env, (const jchar *)paths, np);
	jstring jd = (*env)->NewString(env, (const jchar *)served, nd);
	jlongArray ji = (*env)->NewLongArray(env, n), jz = (*env)->NewLongArray(env, n);
	if (n > 0) {
		(*env)->SetLongArrayRegion(env, ji, 0, n, (const jlong *)ids);
		(*env)->SetLongArrayRegion(env, jz, 0, n, (const jlong *)sizes);
	}
	jboolean ok = (*env)->CallStaticBooleanMethod(env, nativeClass, midShare, jt, js, jp, ji, jz, jd);
	(*env)->DeleteLocalRef(env, jd);
	(*env)->DeleteLocalRef(env, ji);
	(*env)->DeleteLocalRef(env, jz);
	(*env)->DeleteLocalRef(env, jt);
	(*env)->DeleteLocalRef(env, js);
	(*env)->DeleteLocalRef(env, jp);
	envPut(a);
	return ok ? 1 : 0;
}

int gunim_open_served(long long id, const uint16_t *name, int nn, const uint16_t *type, int nt, long long size) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring jn = (*env)->NewString(env, (const jchar *)name, nn);
	jstring jt = (*env)->NewString(env, (const jchar *)type, nt);
	jint ok = (*env)->CallStaticIntMethod(env, nativeClass, midOpenServed, (jlong)id, jn, jt, (jlong)size);
	(*env)->DeleteLocalRef(env, jn);
	(*env)->DeleteLocalRef(env, jt);
	envPut(a);
	return ok;
}

void gunim_stop_served(long long id) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midStopServed, (jlong)id);
	envPut(a);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_servedUse(JNIEnv *env, jclass c, jlong id, jint by) {
	goServedUse(id, by);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_servedEnd(JNIEnv *env, jclass c) {
	goServedEnd();
}

// Go reads into memory of C's own, as a read may take long, and Java moves
// its arrays.
JNIEXPORT jint JNICALL Java_gunim_android_Native_servedRead(JNIEnv *env, jclass c, jlong id, jlong offset, jint size,
	jbyteArray data) {
	if (size < 0 || size > (*env)->GetArrayLength(env, data)) {
		return -1;
	}
	void *buf = malloc(size > 0 ? size : 1);
	if (buf == NULL) {
		return -1;
	}
	int n = goServedRead(id, offset, buf, size);
	if (n > 0) {
		(*env)->SetByteArrayRegion(env, data, 0, n, buf);
	}
	free(buf);
	return n;
}

void gunim_create_document(int code, const uint16_t *name, int nn, const uint16_t *type, int nt) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring jn = (*env)->NewString(env, (const jchar *)name, nn);
	jstring jt = (*env)->NewString(env, (const jchar *)type, nt);
	(*env)->CallStaticVoidMethod(env, nativeClass, midCreateDocument, code, jn, jt);
	(*env)->DeleteLocalRef(env, jn);
	(*env)->DeleteLocalRef(env, jt);
	envPut(a);
}

void gunim_save_folder(int code) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midSaveFolder, code);
	envPut(a);
}

uint16_t *gunim_save(int what, const uint16_t *const *s, const int *ns, int *n) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring j[5];
	for (int i = 0; i < 5; i++) {
		j[i] = (*env)->NewString(env, (const jchar *)s[i], ns[i]);
	}
	jstring r = (jstring)(*env)->CallStaticObjectMethod(env, nativeClass, midSave, what, j[0], j[1], j[2], j[3], j[4]);
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
		r = NULL;
	}
	uint16_t *out = takeString(env, r, n);
	for (int i = 0; i < 5; i++) {
		(*env)->DeleteLocalRef(env, j[i]);
	}
	envPut(a);
	return out;
}

JNIEXPORT void JNICALL Java_gunim_android_Native_saved(JNIEnv *env, jclass c, jint code, jstring place, jstring name,
	jboolean made) {
	jsize nn = (*env)->GetStringLength(env, name), np = place == NULL ? 0 : (*env)->GetStringLength(env, place);
	const jchar *ns = (*env)->GetStringChars(env, name, NULL);
	const jchar *ps = place == NULL ? NULL : (*env)->GetStringChars(env, place, NULL);
	goSaved(code, (uint16_t *)ps, np, (uint16_t *)ns, nn, made);
	if (ps != NULL) {
		(*env)->ReleaseStringChars(env, place, ps);
	}
	(*env)->ReleaseStringChars(env, name, ns);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_back(JNIEnv *env, jclass c) {
	goBack();
}

JNIEXPORT void JNICALL Java_gunim_android_Native_backProgress(JNIEnv *env, jclass c, jint phase, jfloat progress,
	jint edge) {
	goBackProgress(phase, progress, edge);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_look(JNIEnv *env, jclass c) {
	goLook();
}

int gunim_look(float *v) {
	int a;
	JNIEnv *env = envGet(&a);
	jfloatArray j = (jfloatArray)(*env)->CallStaticObjectMethod(env, nativeClass, midLook);
	if (j != NULL) {
		(*env)->GetFloatArrayRegion(env, j, 0, 3, v);
		(*env)->DeleteLocalRef(env, j);
	}
	envPut(a);
	return j != NULL;
}

void gunim_watch_look(void) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midWatchLook);
	envPut(a);
}

void gunim_back_leaves(int on) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midBackLeaves, on ? JNI_TRUE : JNI_FALSE);
	envPut(a);
}

void gunim_leave_app(void) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midLeaveApp);
	envPut(a);
}

int gunim_notify(uint16_t *const *s, const int *ns, int importance, int lock, int parts, int ongoing, const void *icon,
	int nicon) {
	int a;
	JNIEnv *env = envGet(&a);
	jclass sc = (*env)->FindClass(env, "java/lang/String");
	jobjectArray js = (*env)->NewObjectArray(env, 8, sc, NULL);
	for (int i = 0; i < 8; i++) {
		jstring j = (*env)->NewString(env, (const jchar *)s[i], ns[i]);
		(*env)->SetObjectArrayElement(env, js, i, j);
		(*env)->DeleteLocalRef(env, j);
	}
	jbyteArray ji = NULL;
	if (nicon > 0) {
		ji = (*env)->NewByteArray(env, nicon);
		(*env)->SetByteArrayRegion(env, ji, 0, nicon, (const jbyte *)icon);
	}
	jint r = (*env)->CallStaticIntMethod(env, nativeClass, midNotify, js, importance, lock, parts,
		ongoing ? JNI_TRUE : JNI_FALSE, ji);
	if (ji != NULL) {
		(*env)->DeleteLocalRef(env, ji);
	}
	(*env)->DeleteLocalRef(env, js);
	(*env)->DeleteLocalRef(env, sc);
	envPut(a);
	return r;
}

int gunim_notify_on(const uint16_t *channel, int n) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring j = (*env)->NewString(env, (const jchar *)channel, n);
	jboolean on = (*env)->CallStaticBooleanMethod(env, nativeClass, midNotifyOn, j);
	(*env)->DeleteLocalRef(env, j);
	envPut(a);
	return on ? 1 : 0;
}

void gunim_notify_end(const uint16_t *tag, int n) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring j = (*env)->NewString(env, (const jchar *)tag, n);
	(*env)->CallStaticVoidMethod(env, nativeClass, midNotifyEnd, j);
	(*env)->DeleteLocalRef(env, j);
	envPut(a);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_tapped(JNIEnv *env, jclass c, jstring tag) {
	jsize n = (*env)->GetStringLength(env, tag);
	const jchar *s = (*env)->GetStringChars(env, tag, NULL);
	goTapped((uint16_t *)s, n);
	(*env)->ReleaseStringChars(env, tag, s);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_kept(JNIEnv *env, jclass c, jstring refused) {
	if (refused == NULL) {
		goKept(NULL, 0, 0);
		return;
	}
	jsize n = (*env)->GetStringLength(env, refused);
	const jchar *s = (*env)->GetStringChars(env, refused, NULL);
	goKept((uint16_t *)s, n, 1);
	(*env)->ReleaseStringChars(env, refused, s);
}

int gunim_watch_network(long long run, int on) {
	int a;
	JNIEnv *env = envGet(&a);
	jboolean ok = (*env)->CallStaticBooleanMethod(env, nativeClass, midWatchNetwork, (jlong)run, on ? JNI_TRUE : JNI_FALSE);
	envPut(a);
	return ok ? 1 : 0;
}

JNIEXPORT void JNICALL Java_gunim_android_Native_network(JNIEnv *env, jclass c, jlong run, jlong network, jboolean online,
	jboolean internet, jboolean metered, jboolean blocked, jboolean moved) {
	goNetwork(run, network, online, internet, metered, blocked, moved);
}

void gunim_confirm(long long run, const uint16_t *title, int nt, const uint16_t *text, int nx, int strong) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring jt = (*env)->NewString(env, (const jchar *)title, nt);
	jstring jx = (*env)->NewString(env, (const jchar *)text, nx);
	(*env)->CallStaticVoidMethod(env, nativeClass, midConfirm, (jlong)run, jt, jx, strong ? JNI_TRUE : JNI_FALSE);
	(*env)->DeleteLocalRef(env, jt);
	(*env)->DeleteLocalRef(env, jx);
	envPut(a);
}

void gunim_cancel_confirm(long long run) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midCancelConfirm, (jlong)run);
	envPut(a);
}

int gunim_has_screen_lock(void) {
	int a;
	JNIEnv *env = envGet(&a);
	jboolean ok = (*env)->CallStaticBooleanMethod(env, nativeClass, midHasScreenLock);
	envPut(a);
	return ok ? 1 : 0;
}

JNIEXPORT void JNICALL Java_gunim_android_Native_confirmed(JNIEnv *env, jclass c, jlong run, jint answer) {
	goConfirmed(run, answer);
}

void gunim_take_photo(long long run) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midTakePhoto, (jlong)run);
	envPut(a);
}

void gunim_cancel_photo(long long run) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midCancelPhoto, (jlong)run);
	envPut(a);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_photo(JNIEnv *env, jclass c, jlong run, jint answer, jint fd) {
	goPhoto(run, answer, fd);
}

void gunim_camera_start(long long run, int front) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midCameraStart, (jlong)run, front ? JNI_TRUE : JNI_FALSE);
	envPut(a);
}

void gunim_camera_stop(long long run) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midCameraStop, (jlong)run);
	envPut(a);
}

// The planes are the camera's own memory, which stays until this returns.
JNIEXPORT void JNICALL Java_gunim_android_Native_cameraFrame(JNIEnv *env, jclass c, jlong run, jobject y, jobject u, jobject v,
	jint width, jint height, jint yStride, jint uvStride, jint uvPixel, jint turn, jboolean mirror) {
	goCameraFrame(run, (*env)->GetDirectBufferAddress(env, y), (*env)->GetDirectBufferAddress(env, u),
		(*env)->GetDirectBufferAddress(env, v), (*env)->GetDirectBufferCapacity(env, y),
		(*env)->GetDirectBufferCapacity(env, u), (*env)->GetDirectBufferCapacity(env, v),
		width, height, yStride, uvStride, uvPixel, turn, mirror);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_cameraStopped(JNIEnv *env, jclass c, jlong run, jint why) {
	goCameraStopped(run, why);
}

int gunim_vibrate(const long long *ms, int n) {
	int a;
	JNIEnv *env = envGet(&a);
	jlongArray jm = (*env)->NewLongArray(env, n);
	if (n > 0) {
		(*env)->SetLongArrayRegion(env, jm, 0, n, (const jlong *)ms);
	}
	jboolean ok = (*env)->CallStaticBooleanMethod(env, nativeClass, midVibrate, jm);
	(*env)->DeleteLocalRef(env, jm);
	envPut(a);
	return ok ? 1 : 0;
}

void gunim_exclude_gestures(const int *xy, int n) {
	int a;
	JNIEnv *env = envGet(&a);
	jintArray jr = (*env)->NewIntArray(env, n);
	if (n > 0) {
		(*env)->SetIntArrayRegion(env, jr, 0, n, (const jint *)xy);
	}
	(*env)->CallStaticVoidMethod(env, nativeClass, midExclude, jr);
	(*env)->DeleteLocalRef(env, jr);
	envPut(a);
}

int gunim_open_link(const uint16_t *url, int n) {
	int a;
	JNIEnv *env = envGet(&a);
	jstring ju = (*env)->NewString(env, (const jchar *)url, n);
	jboolean ok = (*env)->CallStaticBooleanMethod(env, nativeClass, midOpenLink, ju);
	(*env)->DeleteLocalRef(env, ju);
	envPut(a);
	return ok ? 1 : 0;
}

int gunim_has_compass(void) {
	int a;
	JNIEnv *env = envGet(&a);
	jboolean ok = (*env)->CallStaticBooleanMethod(env, nativeClass, midHasCompass);
	envPut(a);
	return ok ? 1 : 0;
}

void gunim_watch_heading(int on) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midWatchHeading, (jboolean)(on != 0));
	envPut(a);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_heading(JNIEnv *env, jclass c, jfloatArray rotation, jint screen,
	jint accuracy, jfloat error) {
	float r[9];
	(*env)->GetFloatArrayRegion(env, rotation, 0, 9, r);
	goHeading(r, screen, accuracy, error);
}

void gunim_finish(void) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midFinish);
	envPut(a);
}

void gunim_ended(void) {
	int a;
	JNIEnv *env = envGet(&a);
	(*env)->CallStaticVoidMethod(env, nativeClass, midEnded);
	envPut(a);
}

// The JNI methods of gunim.android.Native, which Java calls on its UI
// thread. Each hands over to Go.

JNIEXPORT void JNICALL Java_gunim_android_Native_start(JNIEnv *env, jclass c, jstring zone, jboolean quiet) {
	jsize n = (*env)->GetStringLength(env, zone);
	const jchar *s = (*env)->GetStringChars(env, zone, NULL);
	goStart((uint16_t *)s, n, quiet);
	(*env)->ReleaseStringChars(env, zone, s);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_surfaceChanged(JNIEnv *env, jclass c, jobject surface, jint w, jint h) {
	goSurfaceChanged(ANativeWindow_fromSurface(env, surface), w, h);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_surfaceDestroyed(JNIEnv *env, jclass c, jobject surface) {
	goSurfaceDestroyed(surface != NULL ? ANativeWindow_fromSurface(env, surface) : NULL);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_metrics(JNIEnv *env, jclass c, jfloat density, jfloat rate) {
	goMetrics(density, rate);
}

JNIEXPORT jboolean JNICALL Java_gunim_android_Native_touch(JNIEnv *env, jclass c, jint action, jint id, jfloat x, jfloat y, jlong age) {
	return goTouch(action, id, x, y, age) ? JNI_TRUE : JNI_FALSE;
}

JNIEXPORT void JNICALL Java_gunim_android_Native_finger(JNIEnv *env, jclass c, jint action, jint id, jfloat x, jfloat y, jlong age) {
	goFinger(action, id, x, y, age);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_pinch(JNIEnv *env, jclass c, jint action, jfloat x0, jfloat y0, jfloat x1, jfloat y1) {
	goPinch(action, x0, y0, x1, y1);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_key(JNIEnv *env, jclass c, jboolean down, jint code, jint meta, jint ch, jint repeat) {
	goKey(down, code, meta, ch, repeat);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_keyboard(JNIEnv *env, jclass c, jint px) {
	goKeyboard(px);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_insets(JNIEnv *env, jclass c, jint top, jint right, jint bottom, jint left) {
	goInsets(top, right, bottom, left);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_shown(JNIEnv *env, jclass c, jboolean shown) {
	goShown(shown);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_focus(JNIEnv *env, jclass c, jboolean focused) {
	goFocus(focused);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_edit(JNIEnv *env, jclass c, jstring with, jint r0, jint r1,
	jint s0, jint s1, jint c0, jint c1, jlong seq) {
	jsize n = (*env)->GetStringLength(env, with);
	const jchar *chars = (*env)->GetStringChars(env, with, NULL);
	goEdit((uint16_t *)chars, n, r0, r1, s0, s1, c0, c1, seq);
	(*env)->ReleaseStringChars(env, with, chars);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_text(JNIEnv *env, jclass c, jstring s) {
	jsize n = (*env)->GetStringLength(env, s);
	const jchar *chars = (*env)->GetStringChars(env, s, NULL);
	goText((uint16_t *)chars, n);
	(*env)->ReleaseStringChars(env, s, chars);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_composing(JNIEnv *env, jclass c, jstring s, jint selA, jint selB) {
	jsize n = (*env)->GetStringLength(env, s);
	const jchar *chars = (*env)->GetStringChars(env, s, NULL);
	goComposing((uint16_t *)chars, n, selA, selB);
	(*env)->ReleaseStringChars(env, s, chars);
}

// EGL. One context serves every window: they all draw on the render
// thread, into the one surface Android gives the activity.

static EGLDisplay dpy = EGL_NO_DISPLAY;
static EGLConfig cfg;
static EGLContext ctx = EGL_NO_CONTEXT;
static EGLSurface surf = EGL_NO_SURFACE;
// idle is a 1×1 pbuffer the context is current on while there is no
// window surface: not every EGL can make a context current on none.
static EGLSurface idle = EGL_NO_SURFACE;

int gunim_egl_init(void) {
	dpy = eglGetDisplay(EGL_DEFAULT_DISPLAY);
	if (dpy == EGL_NO_DISPLAY || !eglInitialize(dpy, NULL, NULL)) {
		return eglGetError();
	}
	const EGLint attribs[] = {
		EGL_RENDERABLE_TYPE, EGL_OPENGL_ES3_BIT_KHR,
		EGL_SURFACE_TYPE, EGL_WINDOW_BIT | EGL_PBUFFER_BIT,
		EGL_RED_SIZE, 8, EGL_GREEN_SIZE, 8, EGL_BLUE_SIZE, 8, EGL_ALPHA_SIZE, 8,
		EGL_NONE,
	};
	EGLint n;
	if (!eglChooseConfig(dpy, attribs, &cfg, 1, &n) || n < 1) {
		return eglGetError() != EGL_SUCCESS ? eglGetError() : EGL_BAD_CONFIG;
	}
	const EGLint ctxAttribs[] = {EGL_CONTEXT_CLIENT_VERSION, 3, EGL_NONE};
	ctx = eglCreateContext(dpy, cfg, EGL_NO_CONTEXT, ctxAttribs);
	if (ctx == EGL_NO_CONTEXT) {
		return eglGetError();
	}
	const EGLint pbAttribs[] = {EGL_WIDTH, 1, EGL_HEIGHT, 1, EGL_NONE};
	idle = eglCreatePbufferSurface(dpy, cfg, pbAttribs);
	if (idle == EGL_NO_SURFACE) {
		return eglGetError();
	}
	if (!eglMakeCurrent(dpy, idle, idle, ctx)) {
		return eglGetError();
	}
	return 0;
}

// Frame timestamps, EGL_ANDROID_get_frame_timestamps: Android records
// when each frame swapped lit the screen, from SurfaceFlinger's present
// fence. stamps says the surface keeps them. sent holds the frames
// swapped whose present time is still to come, oldest first: each one's
// frame ID and the CLOCK_MONOTONIC time its swap returned. lag is how
// long the last frame read took from that return to the screen, in
// nanoseconds, or -1 before one has been read.
static PFNEGLGETNEXTFRAMEIDANDROIDPROC nextFrameId;
static PFNEGLGETFRAMETIMESTAMPSANDROIDPROC frameTimestamps;
static PFNEGLGETFRAMETIMESTAMPSUPPORTEDANDROIDPROC timestampSupported;
static int stamps;
#define SENT 8
static struct { EGLuint64KHR id; int64_t swapped; } sent[SENT];
static int nsent;
static int64_t lag = -1;

static int64_t monotonic(void) {
	struct timespec ts;
	clock_gettime(CLOCK_MONOTONIC, &ts);
	return (int64_t)ts.tv_sec * 1000000000 + ts.tv_nsec;
}

// stampsOn has the surface keep frame timestamps, where EGL can and
// they tell when a frame lit the screen: an emulator keeps them, but
// without that.
static void stampsOn(void) {
	stamps = 0;
	nsent = 0;
	const char *ext = eglQueryString(dpy, EGL_EXTENSIONS);
	if (ext == NULL || strstr(ext, "EGL_ANDROID_get_frame_timestamps") == NULL) {
		return;
	}
	nextFrameId = (PFNEGLGETNEXTFRAMEIDANDROIDPROC)eglGetProcAddress("eglGetNextFrameIdANDROID");
	frameTimestamps = (PFNEGLGETFRAMETIMESTAMPSANDROIDPROC)eglGetProcAddress("eglGetFrameTimestampsANDROID");
	timestampSupported = (PFNEGLGETFRAMETIMESTAMPSUPPORTEDANDROIDPROC)eglGetProcAddress("eglGetFrameTimestampSupportedANDROID");
	if (nextFrameId == NULL || frameTimestamps == NULL || timestampSupported == NULL) {
		return;
	}
	if (!timestampSupported(dpy, surf, EGL_DISPLAY_PRESENT_TIME_ANDROID)) {
		return;
	}
	stamps = eglSurfaceAttrib(dpy, surf, EGL_TIMESTAMPS_ANDROID, EGL_TRUE) == EGL_TRUE;
}

int gunim_egl_attach(ANativeWindow *w) {
	gunim_egl_detach();
	surf = eglCreateWindowSurface(dpy, cfg, w, NULL);
	if (surf == EGL_NO_SURFACE) {
		return eglGetError();
	}
	if (!eglMakeCurrent(dpy, surf, surf, ctx)) {
		return eglGetError();
	}
	eglSwapInterval(dpy, 1);
	stampsOn();
	return 0;
}

int gunim_egl_stamps(void) { return stamps; }

void gunim_egl_detach(void) {
	if (surf == EGL_NO_SURFACE) {
		return;
	}
	eglMakeCurrent(dpy, idle, idle, ctx);
	eglDestroySurface(dpy, surf);
	surf = EGL_NO_SURFACE;
}

int gunim_egl_swap(void) {
	EGLuint64KHR id = 0;
	int known = stamps && nextFrameId(dpy, surf, &id);
	if (!eglSwapBuffers(dpy, surf)) {
		return eglGetError();
	}
	if (!known) {
		return 0;
	}
	if (nsent == SENT) {
		memmove(&sent[0], &sent[1], (SENT - 1) * sizeof sent[0]);
		nsent--;
	}
	sent[nsent].id = id;
	sent[nsent].swapped = monotonic();
	nsent++;
	// Read the frames before. The newest that lit the screen gives the
	// lag. Each frame up to the newest Android has told of is done
	// with: one left pending behind it, as a frame dropped may be,
	// never will be. A frame EGL can't read, as one too old for the
	// record, is let go alone.
	const EGLint name = EGL_DISPLAY_PRESENT_TIME_ANDROID;
	int8_t state[SENT]; // 0 pending, 1 told, -1 unread
	int told = -1;
	for (int i = 0; i < nsent; i++) {
		EGLnsecsANDROID at = EGL_TIMESTAMP_INVALID_ANDROID;
		if (!frameTimestamps(dpy, surf, sent[i].id, 1, &name, &at)) {
			state[i] = -1;
			continue;
		}
		if (at == EGL_TIMESTAMP_PENDING_ANDROID) {
			state[i] = 0;
			continue;
		}
		state[i] = 1;
		told = i;
		if (at > sent[i].swapped) {
			lag = at - sent[i].swapped;
		}
	}
	int kept = 0;
	for (int i = told + 1; i < nsent; i++) {
		if (state[i] == 0) {
			sent[kept++] = sent[i];
		}
	}
	nsent = kept;
	return 0;
}

long long gunim_egl_lag(void) { return lag; }

void gunim_window_release(ANativeWindow *w) {
	ANativeWindow_release(w);
}

void gunim_log(const char *line) {
	__android_log_write(ANDROID_LOG_INFO, "gunim", line);
}

void gunim_log_open(void) {
	__android_log_write(ANDROID_LOG_INFO, "gunim", "the program keeps quiet");
}

int gunim_waits(int fd) {
	int flags = fcntl(fd, F_GETFL);
	return flags >= 0 && (flags & O_NONBLOCK) == 0;
}

static void *watchCrash(void *arg) {
	int fd = (int)(intptr_t)arg;
	char buf[512];
	ssize_t n;
	int told = 0;
	while ((n = read(fd, buf, sizeof buf)) > 0 || (n < 0 && errno == EINTR)) {
		if (n > 0 && !told) {
			told = 1;
			__android_log_write(ANDROID_LOG_ERROR, "gunim", "the program crashed");
		}
	}
	return NULL;
}

// A thread of C's own, as Go's stop while the runtime dies. It reads on
// to the end: the runtime would wait for room in a full pipe.
int gunim_watch_crash(int fd) {
	pthread_t t;
	int e = pthread_create(&t, NULL, watchCrash, (void *)(intptr_t)fd);
	if (e == 0) {
		pthread_detach(t);
	}
	return e;
}

// ints calls GunimAudio's method mid with arg, and copies the ints it
// returns into r, n at most. It returns how many it copied, or 0 where
// the call failed.
static int ints(jmethodID mid, int arg, int *r, int n) {
	if (!javaReady() || audioClass == NULL || mid == NULL) {
		return 0;
	}
	int a;
	JNIEnv *env = envGet(&a);
	jintArray got = (*env)->CallStaticObjectMethod(env, audioClass, mid, (jint)arg);
	int k = 0;
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
	} else if (got != NULL) {
		k = (*env)->GetArrayLength(env, got);
		if (k > n) {
			k = n;
		}
		(*env)->GetIntArrayRegion(env, got, 0, k, (jint *)r);
		(*env)->DeleteLocalRef(env, got);
	}
	envPut(a);
	return k;
}

int gunim_audio_route(int device, int *r, int n) { return ints(midAudioRoute, device, r, n); }

int gunim_audio_probe(int usage, int *r, int n) { return ints(midAudioProbe, usage, r, n); }

// The devices GunimAudio told of coming and going: outputs and inputs.
static long long audioOuts, audioIns;
static int audioWatching;

int gunim_audio_watch(void) {
	if (__atomic_load_n(&audioWatching, __ATOMIC_ACQUIRE)) {
		return 1;
	}
	if (!javaReady() || audioClass == NULL || midAudioWatch == NULL) {
		return 0;
	}
	int a;
	JNIEnv *env = envGet(&a);
	jboolean ok = (*env)->CallStaticBooleanMethod(env, audioClass, midAudioWatch);
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
		ok = JNI_FALSE;
	}
	envPut(a);
	if (ok) {
		__atomic_store_n(&audioWatching, 1, __ATOMIC_RELEASE);
	}
	return ok ? 1 : 0;
}

void gunim_audio_changes(long long *out, long long *in) {
	*out = __atomic_load_n(&audioOuts, __ATOMIC_ACQUIRE);
	*in = __atomic_load_n(&audioIns, __ATOMIC_ACQUIRE);
}

JNIEXPORT void JNICALL Java_gunim_android_GunimAudio_devicesChanged(JNIEnv *env, jclass c, jboolean out, jboolean in) {
	(void)env;
	(void)c;
	if (out) {
		__atomic_fetch_add(&audioOuts, 1, __ATOMIC_RELEASE);
	}
	if (in) {
		__atomic_fetch_add(&audioIns, 1, __ATOMIC_RELEASE);
	}
}

// gunim_work has GunimWork do what for Go: schedule, cancel or finish
// work. It returns GunimWork's answer, and -1 where Java is not ready.
int gunim_work(int what, int id, int flags, long long delay, long long maxDelay, long long every, long long flex) {
	if (!javaReady() || workClass == NULL || midWorkCall == NULL) {
		return -1;
	}
	int a;
	JNIEnv *env = envGet(&a);
	jint r = (*env)->CallStaticIntMethod(env, workClass, midWorkCall, (jint)what, (jint)id, (jint)flags, (jlong)delay,
		(jlong)maxDelay, (jlong)every, (jlong)flex);
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
		r = -1;
	}
	envPut(a);
	return r;
}

JNIEXPORT void JNICALL Java_gunim_android_Native_workStarted(JNIEnv *env, jclass c, jint id, jlong network, jint changed) {
	(void)env;
	(void)c;
	goWorkStarted(id, network, changed);
}

JNIEXPORT void JNICALL Java_gunim_android_Native_workStopped(JNIEnv *env, jclass c, jint id) {
	(void)env;
	(void)c;
	goWorkStopped(id);
}
