# Local compatibility change

Source: github.com/jchv/go-webview2, revision 56598839c808 (2026-02-05).
Original license is preserved in LICENSE.

The application creates two WebViews on the same Windows UI thread. Upstream
Dispatch posts a thread message but Run drains only its own window's queue.
This copy shares the dispatch queue across WebViews so the one UI message loop
executes bindings and UI updates from either window. All application WebViews
must remain on the same locked OS thread.
