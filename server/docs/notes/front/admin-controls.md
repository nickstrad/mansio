# Loopback admin controls

Set `admin_listen` to a loopback address to enable these local controls.

| Request | Effect |
| --- | --- |
| `POST /admin/loglevel?level=debug` | Sets the logger level. Also accepts `info` and `warn`. |
| `POST /admin/drain` | Stops admission of new requests. Existing work can finish. |

Readiness and metrics are on the health listener when configured, or the query listener otherwise.
