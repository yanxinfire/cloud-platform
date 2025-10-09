{{- /*
Common helpers for cloud-platform chart
*/ -}}
{{- define "cloud-platform.fullname" -}}
{{- if .Values.nameOverride }}
{{ printf "%s" .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{ printf "%s-%s" .Release.Name "cloud-platform" | trunc 63 | trimSuffix "-" }}
{{- end -}}
{{- end -}}

{{- define "cloud-platform.image" -}}
{{ .Values.image.repository }}:{{ .Values.image.tag }}
{{- end -}}
