{{/*
Build defaultPodOptions structure from flat values
*/}}
{{- define "tricorder.values.security" -}}
defaultPodOptions:
  # tricorder never talks to the Kubernetes API.
  automountServiceAccountToken: false
  enableServiceLinks: false
  hostIPC: false
  hostNetwork: false
  hostPID: false
  # SIGTERM -> not ready -> TRICORDER_MCP_DRAIN -> in-flight requests get up to a
  # 10 s shutdown grace. Keep this at least drain + 10 s.
  terminationGracePeriodSeconds: {{ .Values.terminationGracePeriodSeconds }}
  securityContext:
    runAsNonRoot: true
    runAsUser: 65532
    runAsGroup: 65532
    seccompProfile:
      type: RuntimeDefault
{{- end -}}
