# Hermes RNK in Safari

This alternative to the guest appliance needs only a browser supporting WebAssembly and Web Workers (Safari on iOS 17 supports both), no Apple ID or installed iOS application. It runs `bpp.RunRNKVectors` from the original Go kernel with the original `rnk_tokens.bpp` configuration, on the device, in exact RNK mode. It does not implement the Python byte-model readout or the full Linux Hermes Agent. It neither calls model providers nor sends any coordinates to the server.

Build using Go 1.22 or later:

    bash zoe-native/phone/build-web.sh dist
    python3 -m http.server 8080 --directory dist

Use HTTPS hosting on the iPhone for service worker caching. Open the URL in Safari; optionally choose Share > Add to Home Screen. Once the service worker has cached the assets, ordinary offline reopening is intended to work; Safari storage eviction may require a reload online.

The native browser interface accepts 1–128 vectors, each with eight finite coordinates. Default vectors exercise the original null and nonzero cases. The Go wrapper does not recalculate the partition or replace RNK with a JavaScript algorithm. Each output exposes exact rational coordinates, represented-energy and native carrier results. This browser build leaves iOS and all existing device data unchanged.

Actual validation: Go WebAssembly runtime returned exact null [0,0,0,0,1] and the same four rational paths plus residual as the original ARM64 guest for the default vectors. The host did not have a usable headless browser executable; physical Safari and offline reload still require browser QA. The original kernel and BPP configuration remain unchanged.
