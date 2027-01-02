"""Integrate the prebuilt guest into upstream UTM's normal iOS UI.
The first foreground opening imports once into Documents and starts only
the bundled VM. No hidden system controls, remote management or privileges.
"""
from pathlib import Path
import sys

root = Path(sys.argv[1])

def replace_once(path, old, new):
    p = root / path
    content = p.read_text()
    if content.count(old) != 1:
        raise RuntimeError(f"Upstream source anchor changed: {path}")
    p.write_text(content.replace(old, new, 1))

replace_once("Platform/UTMData.swift", "    /// View: show VM settings",
"""    #if os(iOS) && WITH_QEMU_TCI
    // One foreground launch per UI process, not on return from a stopped VM.
    var laufzeitgeistLaunchStarted = false
    #endif

    /// View: show VM settings""")

replace_once("Platform/Shared/ContentView.swift",
"""                await data.listRefresh()
                await releaseHelper.fetchReleaseNotes()""",
"""                #if os(iOS) && WITH_QEMU_TCI
                if Bundle.main.url(forResource: "Laufzeitgeist.utm", withExtension: "zip") != nil {
                    await data.launchBundledLaufzeitgeist()
                    return
                }
                #endif
                await data.listRefresh()
                await releaseHelper.fetchReleaseNotes()""")

p = root / "Platform/iOS/UTMDataExtension.swift"
s = p.read_text()
marker = "extension UTMData {"
assert s.count(marker) == 1
s = s.replace(marker, marker + """
    #if WITH_QEMU_TCI && os(iOS)
    // Runs from the normal foreground iOS application lifecycle.
    func launchBundledLaufzeitgeist() async {
        guard !laufzeitgeistLaunchStarted else { return }
        laufzeitgeistLaunchStarted = true
        guard let archive = Bundle.main.url(forResource: "Laufzeitgeist.utm", withExtension: "zip") else { return }
        busy = true
        defer { busy = false }
        do {
            let documents = UTMData.defaultStorageUrl
            let destination = documents.appendingPathComponent("Laufzeitgeist.utm", isDirectory: true)
            try await Task.detached(priority: .userInitiated) {
                let fm = FileManager.default
                try fm.createDirectory(at: documents, withIntermediateDirectories: true)
                // Preserve the resident guest and its data across application launches.
                if !fm.fileExists(atPath: destination.path) {
                    let staging = documents.appendingPathComponent(".laufzeitgeist-import-" + UUID().uuidString, isDirectory: true)
                    try fm.createDirectory(at: staging, withIntermediateDirectories: false)
                    defer { try? fm.removeItem(at: staging) }
                    // Use UTM's own path-checked archive extraction, in the app's sandbox.
                    let extracted = try UTMDownloadVMTask(for: archive).partialUnzipOnlyUtmVM(zipFileURL: archive, destinationFolder: staging, fileManager: fm)
                    guard extracted.lastPathComponent == "Laufzeitgeist.utm",
                          fm.fileExists(atPath: extracted.appendingPathComponent("config.plist").path),
                          fm.fileExists(atPath: extracted.appendingPathComponent("Data/guest.qcow2").path) else {
                        throw NSError(domain: "Laufzeitgeist", code: 1, userInfo: [NSLocalizedDescriptionKey: "The bundled virtual machine is incomplete."])
                    }
                    // Same-volume rename; only a complete extraction becomes visible.
                    try fm.moveItem(at: extracted, to: destination)
                }
            }.value
            await listRefresh()
            guard let vm = virtualMachines.first(where: { $0.isLoaded && isSameFile($0.pathUrl, as: destination) }) else {
                throw NSError(domain: "Laufzeitgeist", code: 2, userInfo: [NSLocalizedDescriptionKey: "Laufzeitgeist could not be loaded."])
            }
            listSelect(vm: vm)
            run(vm: vm)
        } catch {
            showErrorAlert(message: error.localizedDescription)
        }
    }
    #endif

""",1)
p.write_text(s)

