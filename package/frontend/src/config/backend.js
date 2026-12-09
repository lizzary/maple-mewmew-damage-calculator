// Where the calculator API lives. Rebuild (`npm run build`) after changing it.
//
// Empty (the default): local mode. The Go server hosts this page and answers /api
// on the same address, and the page offers program updates.
//
// An address: API mode, for a frontend deployed apart from a backend that runs with
// `mode = "api"` in its config.toml. Every request goes to that address and the
// update controls are hidden. Accepted forms:
//   '192.168.1.20'              port 6543, the backend's default
//   '192.168.1.20:9000'
//   'http://192.168.1.20:9000'
//   'https://calc.example.com'  scheme given: that scheme's default port
export const backendAddress = '';
