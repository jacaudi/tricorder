## Appendix E: Composable Builder

**Referenced by:** §5.3 (composable builders)

The composable builder pattern addresses configs with tree-shaped structure: a parent config that composes independently-configured sub-structures. The key properties are progressive disclosure (simplest config first, features opt-in) and additive modification (new features = new lines, not changed lines).

### Minimal Config — Two Lines, Working VPC

```go
nonroute := network.NonroutableGroup(routes.NAT).InAZs("a", "b")
public := network.PublicGroup("100.64.0.0/20").InAZs("a", "b")

_, err := network.NewConfig("my-vpc").
    InEnvironment("dev").
    InRegion(regions.USWest2).
    WithNonroutable(nonroute).
    WithPublic(public).
    Build(stack)
```

`NonroutableGroup` encodes the domain constraint (always `10.255.0.0/16`). `PublicGroup` encodes its constraint (always IGW routing). The user decides only what matters: route mode and AZs.

### Adding Features Incrementally

Start from the minimal config. Each feature is one more line — nothing moves, nothing breaks:

```go
// Sub-builders: each concern is independently configured
private := network.Group("10.188.42.0/26", routes.None).
    InAZs("a", "b").
    Tag("NetworkGroup", "private").
    Tag("private", "true")

nonroute := network.NonroutableGroup(routes.None).
    InAZCount(4).
    Tag("NetworkGroup", "nonroute")

// Parent builder: composes sub-builders, each feature is one line
_, err := network.NewConfig("my-vpc").
    InEnvironment("production").
    InRegion(regions.USWest2).
    WithPrivate(private).
    WithNonroutable(nonroute).
    WithPrivateNAT("10.0.0.0/8").
    WithGatewayEndpoints("nonroute", endpoints.S3).
    MergeTags(map[string]string{"Team": "platform"}).
    Build(stack)
```

### Sub-Builders for Repeated Structures

When the parent has multiple instances of the same kind (node groups, pipeline stages), each instance gets its own sub-builder. The parent doesn't know or care about the sub-builder's internals:

```go
system := eks.NodeGroup("system").
    InstanceType("m6i.large").
    InAZCount(2).
    MinSize(2).MaxSize(4).
    Tag("workload", "system")

app := eks.NodeGroup("app").
    InstanceType("m6i.xlarge").
    InAZCount(4).
    MinSize(4).MaxSize(20).
    Tag("workload", "application")

_, err := eks.NewCluster("my-cluster").
    InRegion(regions.USWest2).
    WithVPC(vpcOut).
    WithNodeGroup(system).
    WithNodeGroup(app).
    WithAddon(eks.CoreDNS).
    WithAddon(eks.VPCCni).
    Build(stack)
```

Adding a third node group is one variable definition + one `WithNodeGroup()` line. No existing lines change.

### Pattern Summary

| Concern | How it's handled |
|---------|-----------------|
| Required values | Constructor parameters: `Group(cidr, mode)`, `NewCluster(name)` |
| Domain constraints | Specialized constructors: `NonroutableGroup()` always sets the CIDR, `PublicGroup()` always sets IGW |
| Optional per-node config | Fluent methods on sub-builder: `.InAZs()`, `.Tag()`, `.MinSize()` |
| Composition | Parent `With*`/`Add*` methods accept finished sub-builders |
| Cross-cutting config | Parent methods after composition: `.MergeTags()`, `.WithPrivateNAT()` |
| Finalization | `.Build(stack)` validates and produces the result |

---

