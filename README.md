# iria-demo

Small applications written to **fail on purpose**, in ways an AI operations platform should detect and
explain. They are the demo scenarios of IRIA Operae: each one is deployed in a Kubernetes cluster, broken
at the moment the presenter chooses, and removed afterwards.

They are demos. None of this is meant for production.

## Applications

| Folder | What it is | What goes wrong |
|---|---|---|
| [`orders/`](orders/) | Go service with an internal settlement job that books orders every 20 s, with a discount per sales region | Version **v2** refactors how the discount is looked up and crashes with a `panic` on the first order of a region with no discount agreement. The pod ends in `CrashLoopBackOff` |

## Versions are git tags

Every version of an application is a **git tag** (`orders-v1`, `orders-v2`), and a version that brings a bug
is **one commit on top of the good one**, so the difference between both is exactly the change that broke it.

| Tag | Image | |
|---|---|---|
| `orders-v1` | `docker.io/jfvilasoutlook/iria-demo-orders:v1` | healthy |
| `orders-v2` | `docker.io/jfvilasoutlook/iria-demo-orders:v2` | crashes 40 s after starting |

The tags that carry a bug live on branches of their own (`demo/orders-v2`); `main` keeps the healthy code.

## Where the code comes from

Every image carries the OCI labels `org.opencontainers.image.source` (this repository) and
`org.opencontainers.image.revision` (the commit of its tag), and the demo pods are annotated with the same
two keys. A diagnosis can therefore open the source **at the exact revision that runs**.

## Building

```bash
./build.sh orders v1              # builds from the tag orders-v1 and pushes
./build.sh orders v2 --no-push    # build only
```

The image is built from the content of the tag (`git archive`), never from the working tree.
`IRIA_DEMO_REGISTRY` changes the registry (`docker.io/jfvilasoutlook` by default).
