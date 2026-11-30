// Package app is the composition root. [New] describes slab's dependencies
// as one go-core graph and builds the command tree on go-cli-sdk over it;
// [App.Run] dispatches the process arguments over that tree as a
// go-cli-sdk cli.Program. The package is one file per layer, so its table
// of contents is slab's layer list:
//
//   - app.go: [App], [New], and [Nodes], which call the layer files'
//     define and mount functions in layer order, lowest first;
//   - infrastructure.go: defineInfrastructure, the lifecycle configuration
//     node, one node per run setting (base, grafana, repo, no color, nats,
//     nats stream, and nats prefix), each read in its constructor from its
//     default and its SLAB_* variable with its root flag (--base,
//     --grafana, --repo, --no-color, --nats, --nats-stream, --nats-prefix)
//     overriding them, the client node, the HTTP client to the service
//     bound to the base node's URL, and the broker node, the NATS broker
//     bound as a non-owner to the service's stream, a lifecycle Starter;
//     the root flags, accepted at any depth; and the output source the
//     families on the tree render through, over the no color node;
//   - domain.go and admin.go: mountDomain, one root.Add(pkg.Commands(...)...)
//     per domain (org and docs), and mountAdmin, the admin command over the
//     database and storage families;
//   - events.go: mountEvents, the events command over the broker node;
//   - scenario.go: defineScenarioNodes, the need nodes the scenarios
//     declare (service and grafana up, each a lifecycle Starter that probes
//     what it names before a scenario's first step), and mountScenarios,
//     go-cli-sdk's scenario parent over the scenarios package, one leaf per
//     scenario, each declaring the nodes it reads, and the root's help
//     Footer, the same scenario listing the parent's help ends with;
//   - version.go: the version command, which declares no nodes.
//
// [Nodes] holds one handle per node: each define function fills its own
// part of one Nodes value. Each field's node is named for the field, so no
// comment names it; test/graph_test.go checks that rule with go-core's
// graphtest.CheckNames, and checks that every leaf of the tree, as
// Command.Leaves yields it, builds its nodes without dropping an order and
// with grafana up above service wherever it builds both. Defining the
// nodes constructs nothing. A command declares the nodes it needs with
// Use; the dispatcher builds them, with the lifecycle configuration node,
// only when the command runs, and shuts them down when it returns. A run
// that builds nothing, such as help, a usage error, or version, reads no
// configuration. The root's PreRun
// records which root flags a dispatch set, so a setting's node applies its
// flag over its variable only when the flag was given. No aggregate
// configuration gathers the settings: a command declares only the ones it
// reads. Every command dispatches through go-cli-sdk.
//
// The domain families mount directly on the root: slab has no container
// command for the domains the way the service has an /api group. The admin
// endpoints share the service's base URL with the domain ones, so both
// trees send through the same client node; the admin command and the
// scenario parent declare no node themselves, so writing the scenario
// listing builds nothing.
//
// grafana up is ordered after service by graph.After. go-core's lifecycle
// starts a System's nodes in layers by longest dependency path and stops at
// the first layer with a failure, and grafana up, reading only the grafana
// setting, would otherwise sit in a lower layer than service, which reads
// base and client: with both down, Grafana's failure would be reported and
// service's never probed. The After edge puts grafana up a layer above
// service whenever both are in the System, so with nothing running the
// failure names service and mise run serve. After builds nothing, so a
// scenario that declares only grafana up does not gain service.
//
// The App publishes its composition: [App.Graph], [App.Nodes], and
// [App.Root] return the graph, a handle on each of its nodes, and the
// command tree. The program itself never calls them; they are for a caller
// that observes what a run builds, Replaces a node's constructor with a
// substitute, or adds a command over the nodes, before the App runs.
//
// The package exports:
//
//   - [App] and [New], which assemble the program and run it
//   - [Nodes], the graph's nodes
package app
