{{/*
Return the proper microseg image name
*/}}
{{- define "microseg.image" -}}
{{- $registryName := (include "common.tplvalues.render" ( dict "value" .Values.image.registry "context" $)) -}}
{{- $repositoryName := (include "common.tplvalues.render" ( dict "value" .Values.image.repository "context" $)) -}}
{{- $imageName := .Values.image.name -}}
{{- $tag := .Values.image.tag | toString -}}
{{- printf "%s/%s/%s:%s" $registryName $repositoryName $imageName $tag -}}
{{- end -}}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "microseg.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" -}}
{{- end -}}
