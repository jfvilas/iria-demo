# iria-demo

Small applications written to **fail on purpose**, in ways an AI operations platform should detect and
explain. They are the demo scenarios of IRIA Operae: each one is deployed in a Kubernetes cluster, broken
at the moment the presenter chooses, and removed afterwards.

They are demos. None of this is meant for production.

## Applications

| Folder | What it is | What goes wrong |
|---|---|---|
| [`orders/`](orders/) | Go service with an internal settlement job that books orders every 20 s, with a discount per sales region | **v2** refactors how the discount is looked up and panics on the first order of a region with no discount agreement: `CrashLoopBackOff` |
| [`shop/`](shop/) | A web shop on PostgreSQL: the page and its API in one Spring Boot application. Ready means the database and the catalogue answer | **shop-leak** does not give a connection back when an order is out of stock, and the pool runs dry. **shop-migration** reads a column nobody created. Besides, the database can go down, or the application can get a wrong password |
| [`loggen/`](loggen/) | A log generator with four profiles; the first two are switched at run time from a ConfigMap | Profile `shop`: a database incident with one cause behind many lines. Profile `shop-scenarios`: a steady log whose messages change, stop, or come far more often. Profile `ab`: a stable version and its canary, which adds an error, drops a message and triples another. Profile `scale`: the same A/B with many pods, each at its own rate, and thousands of different messages |
| [`bank/`](bank/) | Three Go microservices of a small bank: `login`, `position` and `liabilities` | **bank-v2** stops checking, in `liabilities`, that a loan's account is still open, and panics at start on the loan of a closed account: `CrashLoopBackOff` |
| [`gitops/`](gitops/) | Not an application: [`web.yaml`](gitops/web.yaml), the Deployment the GitOps demo keeps in sync. A sync pod in the cluster applies it from `master` every 30 s | Nothing breaks: an AI bot proposes a change to this file as a **pull request** (scale `web`), a person merges it, and the cluster follows. A change made by hand in the cluster is undone at the next sync |
| [`gitops/argocd/`](gitops/argocd/) | Not an application: [`web.yaml`](gitops/argocd/web.yaml), the Deployment the Argo CD demo deploys. A minimal Argo CD in the cluster syncs this folder from `master` every 30 s, healing what is changed by hand | Nothing breaks: asked to change `web`, an AI bot finds that Argo CD manages it and proposes the change to this file as a **pull request**, without being told the file; merged, Argo CD applies it |
| [`secrets/`](secrets/) | Not an application: the `pause` image (no OS, no packages, no CVE) with two private keys in its layers, made at build time and never committed | A secret scanner (Trivy) finds the two keys, and nothing else. 1 MB, so the scan takes seconds |

## Versions are git tags

Every version of an application is a **git tag**, and a version that brings a bug is **one commit on top of the
good one**, so the difference between both is exactly the change that broke it. The tags that carry a bug live
on branches of their own (`demo/<tag>`); `master` keeps the healthy code.

| Tag | Image | |
|---|---|---|
| `orders-v1` | `docker.io/jfvilasoutlook/iria-demo-orders:v1` | healthy |
| `orders-v2` | `docker.io/jfvilasoutlook/iria-demo-orders:v2` | crashes 40 s after starting |
| `shop-good` | `docker.io/jfvilasoutlook/iria-demo-shop:good` | healthy |
| `shop-leak` | `docker.io/jfvilasoutlook/iria-demo-shop:leak` | leaks a connection on every out-of-stock order |
| `shop-migration` | `docker.io/jfvilasoutlook/iria-demo-shop:migration` | reads `product.discount_code`, which does not exist |
| `loggen-v1` | `docker.io/jfvilasoutlook/iria-demo-loggen:v1` | |
| `loggen-v2` | `docker.io/jfvilasoutlook/iria-demo-loggen:v2` | profile `shop-scenarios` with more than a hundred different messages |
| `loggen-v3` | `docker.io/jfvilasoutlook/iria-demo-loggen:v3` | profile `ab` (`LOGGEN_MESSAGES`, `LOGGEN_RATE`, variant `canary`); no startup line, which a baseline never has |
| `loggen-v4` | `docker.io/jfvilasoutlook/iria-demo-loggen:v4` | profile `ab` with 200 different messages, a rate with decimals and the canary's differences by variable (`LOGGEN_CANARY_ERROR_PCT`, `LOGGEN_CANARY_DROP`, `LOGGEN_CANARY_TRIPLE`) |
| `loggen-v5` | `docker.io/jfvilasoutlook/iria-demo-loggen:v5` | profile `scale`: up to 5000 generated messages (`LOGGEN_MESSAGES`), each one a different template for a miner; every pod picks its rate at start between `LOGGEN_RATE_MIN` and `LOGGEN_RATE_MAX` (1 to 500 lines a second); the canary's differences as in v4 |
| `loggen-v6` | `docker.io/jfvilasoutlook/iria-demo-loggen:v6` | profile `scale` with messages like a real log: 20 to 25 words and 100 to 200 characters, a sentence and up to five `key=value` fields; still one template each for a miner |
| `loggen-v7` | `docker.io/jfvilasoutlook/iria-demo-loggen:v7` | profile `scale` as a real application logs: how often each message comes follows Zipf (a few say most of the log, a long tail comes now and then), and every line carries two values that change (a latency, a user, an address, a span…) and never change its template |
| `bank-v1` | — (source only) | `login`, `position` and `liabilities`, healthy |
| `bank-v2` | — (source only) | `liabilities` panics at start on the loan of a closed account |
| `secrets-v1` | `docker.io/jfvilasoutlook/iria-demo-secrets:v1` | two private keys, `/app/config/id_rsa` and `/app/config/deploy-key.pem` |

The `bank` tags have no image: the demo runs stand-ins of the three services and annotates their pods with the
revision of the tag, so a diagnosis reads this code.

## Where the code comes from

Every image carries the OCI labels `org.opencontainers.image.source` (this repository) and
`org.opencontainers.image.revision` (the commit of its tag), and the demo pods are annotated with the same
two keys. A diagnosis can therefore open the source **at the exact revision that runs**.

## Building

```bash
./build.sh orders v1              # builds from the tag orders-v1 and pushes
./build.sh shop leak --no-push    # builds from the tag shop-leak, without pushing
```

The image is built from the content of the tag (`git archive`), never from the working tree.
`IRIA_DEMO_REGISTRY` changes the registry (`docker.io/jfvilasoutlook` by default).
