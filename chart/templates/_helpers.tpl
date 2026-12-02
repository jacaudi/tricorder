{{/*
Return the full name for the chart
*/}}
{{- define "tricorder.fullname" -}}
{{- include "bjw-s.common.lib.chart.names.fullname" . -}}
{{- end -}}

{{/*
Return the chart name
*/}}
{{- define "tricorder.name" -}}
{{- include "bjw-s.common.lib.chart.names.name" . -}}
{{- end -}}
