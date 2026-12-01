{{/*
Build serviceAccount structure from flat values
*/}}
{{- define "tricorder.values.serviceaccount" -}}
serviceAccount:
  main:
    enabled: {{ .Values.serviceAccount.create }}
    {{- if .Values.serviceAccount.name }}
    forceRename: {{ .Values.serviceAccount.name }}
    {{- end }}
    {{- with .Values.serviceAccount.annotations }}
    annotations:
      {{- toYaml . | nindent 6 }}
    {{- end }}
{{- end -}}
