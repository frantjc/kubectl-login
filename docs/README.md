# kubectl-login

kubectl-login is a [kubernetes/client-go](https://github.com/kubernetes/client-go) auth exec tool for various OIDC providers. It gets a token for an audience from the first provider that is available, and caches it until shortly before it expires.

- [Install](#install): Go or mise.
- [Use](#use): configuring the kube-apiserver and `~/.kube/config`.
- [Providers](#providers): GitHub Actions and AWS.

## Install

With [mise](https://mise.jdx.dev):

```sh
mise use --global github:frantjc/kubectl-login
```

With Go:

```sh
go install github.com/frantjc/kubectl-login/cmd/kubectl-login@latest
```

Or download a binary from the [latest GitHub release](https://github.com/frantjc/kubectl-login/releases/latest).

## Use

kubectl-login is a [client-go credential plugin](https://kubernetes.io/docs/reference/access-authn-authz/authentication/#client-go-credential-plugins). Configure your cluster's kube-apiserver to trust the providers' tokens by passing the first document below to its `--authentication-config` flag, and `kubectl` to get tokens from `kubectl-login` by using the second's user in your `~/.kube/config`'s `current-context`:

```yaml
---
# kube-apiserver-authentication-config.yaml
apiVersion: apiserver.config.k8s.io/v1
kind: AuthenticationConfiguration
jwt:
  - issuer:
      url: # <$(aws iam get-outbound-web-identity-federation-info --output text --query IssuerIdentifier)>
      audiences:
        - # <your audience>
    claimMappings:
      username:
        claim: sub
        prefix: "aws:"
  - issuer:
      url: https://token.actions.githubusercontent.com
      audiences:
        - # <your audience>
    claimMappings:
      username:
        claim: actor
        prefix: "github-actions:"
# ...
---
# ~/.kube/config
apiVersion: v1
kind: Config
users:
  - name: kubectl-login
    user:
      exec:
        apiVersion: client.authentication.k8s.io/v1
        command: kubectl-login
        interactiveMode: IfAvailable
        installHint: https://github.com/frantjc/kubectl-login/blob/main/INSTALL_HINT.md
        args:
          - --audience
          - # <your audience>
# ...
```

## Providers

kubectl-login tries each provider in this order, and uses the first one that is available:

| Provider | Available when | Issuer |
| --- | --- | --- |
| GitHub Actions | `GITHUB_ACTIONS` is `true` and the workflow has `id-token: write` permissions. | `https://token.actions.githubusercontent.com` |
| AWS | `aws` >= v2.32.5 is on the `PATH`. [Set it up](https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-getting-started.html). | `aws iam get-outbound-web-identity-federation-info --output text --query IssuerIdentifier` |

## Flags

<!-- kubectl-login --help -->

```
Usage:
  kubectl-login [flags]

Flags:
  -a, --audience string   Token audience
  -c, --cache string      Token cache (default "file://~/.kube/cache/login")
  -h, --help              Help for kubectl-login
      --version           Version for kubectl-login
```

<!-- /kubectl-login --help -->
