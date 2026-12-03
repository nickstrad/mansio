# 0015. One Go node with local SQLite files

Mansio is being rebuilt around a complete local request path. The TypeScript SDK runs the handler and sends
document operations to one Go node. Each tenant and app pair uses a local SQLite file. A mutation acknowledges
after SQLite commits. Restarting the node against the same directory reopens those files.

The node verifies Ed25519 tickets using a local public key file. It uses local schemas to initialize
databases. Distributed placement, remote durability, and host recovery can be designed after the local path is
established. This decision supersedes ADR 0012's credential and control-plane design.
