{{/*
Build controllers structure from flat values
*/}}
{{- define "tricorder.values.controllers" -}}
controllers:
  main:
    type: deployment
    replicas: {{ .Values.controller.replicas }}
    strategy: {{ .Values.controller.strategy }}
    {{- if and (not .Values.serviceAccount.create) .Values.serviceAccount.name }}
    serviceAccount:
      name: {{ .Values.serviceAccount.name }}
    {{- end }}
    containers:
      main:
        image:
          repository: {{ .Values.image.repository }}
          tag: {{ .Values.image.tag | default (printf "v%s" .Chart.AppVersion) | quote }}
          pullPolicy: {{ .Values.image.pullPolicy }}
        args:
          - mcp
        {{- /* The fixed address wins; a fresh dict is the merge target, so .Values is not mutated. */}}
        env:
          {{- toYaml (merge (dict "TRICORDER_MCP_ADDR" "0.0.0.0:8080") (.Values.env | default dict)) | nindent 10 }}
        {{- with .Values.envFrom }}
        envFrom:
          {{- toYaml . | nindent 10 }}
        {{- end }}
        resources:
          {{- toYaml .Values.resources | nindent 10 }}
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities:
            drop:
              - ALL
        probes:
          startup:
            enabled: true
            custom: true
            spec:
              httpGet:
                path: /readyz
                port: 8080
              periodSeconds: 2
              failureThreshold: 15
          # No dependency, no I/O: never point liveness at /readyz, which is 503 while draining.
          liveness:
            enabled: true
            custom: true
            spec:
              httpGet:
                path: /healthz
                port: 8080
              periodSeconds: 10
              timeoutSeconds: 2
              failureThreshold: 3
          readiness:
            enabled: true
            custom: true
            spec:
              httpGet:
                path: /readyz
                port: 8080
              periodSeconds: 5
              failureThreshold: 2
{{- end -}}
