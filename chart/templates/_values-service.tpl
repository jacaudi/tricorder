{{/*
Build service structure from flat values
*/}}
{{- define "tricorder.values.service" -}}
service:
  main:
    controller: main
    type: {{ .Values.service.type }}
    ports:
      http:
        port: {{ .Values.service.port }}
        targetPort: 8080
        protocol: HTTP
{{- end -}}
