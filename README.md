# Vira

A Brazilian Truco game with public and private rooms for one to four people. Angular 20 and a single Go 1.25 server communicate via binary JSON frames on /ws. The lobby lists public rooms with free seats over the same WebSocket. Invite-only rooms stay hidden. The host starts the game and further joins are rejected. Vacant seats are filled by bots.

## Repository layout

- `frontend/` contains the Angular workspace, UI, styles and development proxy.
- `backend/` contains the Go module, WebSocket server, game rules, tests and WebAssembly entry point.
- `scripts/` contains the local launcher, port selection and solo packaging.
- The root npm workspace and lockfile manage frontend dependencies. The local Go workspace isolates the game from the parent project.

## Local development

Run from the repository root with Go 1.25 and Node 22.17 or newer in the Node 22 line.

```powershell
npm ci
npm start
```

Open the Local URL printed by Angular. The launcher prefers ports 20510 and 20511, then selects another available pair in 20000-21000. Angular watches frontend changes and proxies /ws to the selected Go port. Restart npm start after Go changes. Ctrl+C stops both processes.

## Serving the compiled application

Run the following commands from the repository root.

```powershell

npm ci
npm run build
npm test
go -C backend run .
```

Open http://127.0.0.1:20500. Invite other players before starting. Set VIRA_ADDR to change the default loopback listener for remote peers. A public deployment needs HTTPS, WebSocket upgrades and appropriate access controls.

## Rules and limits

Partners sit opposite. The first team to 12 wins. The next rank after the turned card is trump. Suits ascend diamonds, spades, hearts, clubs. Raises follow 1, 3, 6, 9, 12. The next opponent answers for the team. At 11 points the stake automatically becomes three, except at 11–11 where it is one. Players can see their own cards at 11–11.

Entry amounts of 10 to 100 whole virtual reais are illustrative. The displayed pot is split equally between winners. No wallet, deposits, payments or withdrawals exist.

Each connection owns a seat. Invitations are random bearer links. State lives in memory and disappears on restart or when the last player leaves. A bot acts after 30 seconds and replaces disconnected players during play. There is no seat recovery. The server validates revision, turn and card ownership. Slow connections receive coalesced snapshots.

CI runs the WebSocket integration test with go -C backend test -race -tags integration ./... using an HTTP server over in-memory connections.


The Windows launcher Abrir-Vira.cmd uses port 20506 and checks HTTP and WebSocket connectivity. If startup fails it opens Jogar-Truco.html when available.



## Standalone solo build

Build the Angular application and package the Go engine from the repository root.

```powershell
npm run build
npm run solo
```

Open Jogar-Truco.html directly in a modern browser. It includes the Angular bundle and Go game engine. No network, accounts or multiplayer are used in this mode.
