--- vendor/github.com/google/go-tpm-tools/simulator/internal/internal_cgo.go.orig	2026-11-12 16:17:52 UTC
+++ vendor/github.com/google/go-tpm-tools/simulator/internal/internal_cgo.go
@@ -43,6 +43,7 @@ package internal
 // #cgo LDFLAGS: -lcrypto
 //
 // #include <stdlib.h>
+// #include "Platform.h"
 // #include "Tpm.h"
 //
 // void sync_seeds() {
