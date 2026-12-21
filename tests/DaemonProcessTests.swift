import Foundation

@main
struct DaemonProcessTests {
    static func main() {
        let suite = UUID().uuidString
        let defaults = UserDefaults(suiteName: suite)!

        let base = ["PATH": "/usr/bin", "STNOUPGRADE": "true"]
        let keys = ["all_proxy", "ALL_PROXY", "http_proxy", "HTTP_PROXY",
                    "https_proxy", "HTTPS_PROXY", "no_proxy", "NO_PROXY"]
        var inherited = ["PATH": "/usr/bin"]
        for key in keys {
            inherited[key] = "inherited"
        }

        var failures = 0
        func check(_ name: String, expected: [String: String]) {
            let actual = DaemonProcess.launchEnvironment(inheriting: inherited, defaults: defaults)
            let differences = Set(actual.keys).union(expected.keys).filter { actual[$0] != expected[$0] }
            if !differences.isEmpty {
                print("FAIL \(name): unexpected values for \(differences.sorted())")
                failures += 1
            }
        }

        check("unset preference", expected: base)
        defaults.set(" socks5://localhost:1080 ", forKey: "ProxyURL")
        defaults.set(false, forKey: "UseProxy")
        check("disabled with saved URL", expected: base)

        defaults.set(true, forKey: "UseProxy")
        var enabled = inherited
        enabled["STNOUPGRADE"] = "true"
        enabled["all_proxy"] = "socks5://localhost:1080"
        enabled["ALL_PROXY"] = "socks5://localhost:1080"
        enabled["no_proxy"] = "inherited,127.0.0.1,localhost"
        enabled["NO_PROXY"] = "inherited,127.0.0.1,localhost"
        check("enabled with bypass hosts", expected: enabled)

        defaults.set("  ", forKey: "ProxyURL")
        check("blank URL", expected: base)
        defaults.removePersistentDomain(forName: suite)
        if failures > 0 { exit(1) }
        print("Daemon proxy tests passed")
    }
}
