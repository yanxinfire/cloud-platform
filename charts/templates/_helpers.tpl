{{- /*
Common helpers for cloud-platform chart
*/ -}}
{{- define "cloud-platform.fullname" -}}
{{- if .Release.Name }}
{{- .Release.Name -}}
{{- else }}
{{- .Chart.Name -}}
{{- end }}
{{- end }}

{{- define "cloud-platform.image" -}}
{{- .Values.image.repository -}}:{{- .Values.image.tag -}}
{{- end -}}