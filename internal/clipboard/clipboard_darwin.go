//go:build darwin && cgo

package clipboard

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <stdlib.h>
#include <string.h>

static long cb_change(void) { return (long)[[NSPasteboard generalPasteboard] changeCount]; }

// cb_image returns malloc'd PNG bytes (caller frees) or NULL.
static void *cb_image(int *len) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSData *d = nil, *tiff = nil;
		// An image file copied in Finder. Check this first: Finder also puts
		// the file's icon on the pasteboard as TIFF, which would otherwise
		// paste a generic document icon instead of the picture.
		NSArray *urls = [pb readObjectsForClasses:@[[NSURL class]]
			options:@{NSPasteboardURLReadingFileURLsOnlyKey: @YES}];
		for (NSURL *u in urls) {
			NSImage *img = [[NSImage alloc] initWithContentsOfURL:u];
			if (img != nil) { tiff = [img TIFFRepresentation]; break; }
		}
		if (tiff == nil) {
			d = [pb dataForType:NSPasteboardTypePNG];
			if (d == nil) tiff = [pb dataForType:NSPasteboardTypeTIFF];
		}
		if (tiff != nil) {
			NSBitmapImageRep *rep = [NSBitmapImageRep imageRepWithData:tiff];
			d = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
		}
		if (d == nil || d.length == 0) return NULL;
		*len = (int)d.length;
		void *buf = malloc(d.length);
		memcpy(buf, d.bytes, d.length);
		return buf;
	}
}

static int cb_set_png(const void *bytes, int len) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		[pb clearContents];
		NSData *d = [NSData dataWithBytes:bytes length:len];
		return [pb setData:d forType:NSPasteboardTypePNG] ? 1 : 0;
	}
}

static char *cb_text(void) {
	@autoreleasepool {
		NSString *s = [[NSPasteboard generalPasteboard] stringForType:NSPasteboardTypeString];
		if (s == nil) return NULL;
		return strdup(s.UTF8String);
	}
}

// cb_files returns the copied file paths as NUL-separated bytes (caller
// frees), or NULL when no files are on the clipboard.
static char *cb_files(int *len) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSArray *urls = [pb readObjectsForClasses:@[[NSURL class]]
			options:@{NSPasteboardURLReadingFileURLsOnlyKey: @YES}];
		NSMutableData *buf = [NSMutableData data];
		for (NSURL *u in urls) {
			if (!u.isFileURL) continue;
			NSString *path = u.path;
			if (path == nil) continue;
			const char *s = path.fileSystemRepresentation;
			if (s == NULL) continue;
			[buf appendBytes:s length:strlen(s) + 1];
		}
		if (buf.length == 0) return NULL;
		*len = (int)buf.length;
		char *out = malloc(buf.length);
		if (out == NULL) return NULL;
		memcpy(out, buf.bytes, buf.length);
		return out;
	}
}
*/
import "C"

import (
	"bytes"
	"unsafe"
)

func changeCount() int64 { return int64(C.cb_change()) }

func readImage() []byte {
	var n C.int
	p := C.cb_image(&n)
	if p == nil {
		return nil
	}
	defer C.free(p)
	return C.GoBytes(p, n)
}

func writeImage(png []byte) bool {
	if len(png) == 0 {
		return false
	}
	return C.cb_set_png(unsafe.Pointer(&png[0]), C.int(len(png))) == 1
}

func readText() string {
	p := C.cb_text()
	if p == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}

func readFiles() []string {
	var n C.int
	p := C.cb_files(&n)
	if p == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(p))
	var out []string
	for _, s := range bytes.Split(C.GoBytes(unsafe.Pointer(p), n), []byte{0}) {
		if len(s) > 0 {
			out = append(out, string(s))
		}
	}
	return out
}
