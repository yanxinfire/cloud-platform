{{/* vim: set filetype=mustache: */}}
{{/*
Expand the name of the chart.
*/}}
{{- define "common.names.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "common.names.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "common.names.fullname" -}}
{{- $prefixName := default "csec" .Values.global.prefixName -}}
{{- if .Values.fullnameOverride -}}
{{- printf "%s-%s" $prefixName .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- $name := default .Chart.Name .Values.nameOverride -}}
{{- if contains $name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s-%s" $prefixName .Release.Name $name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- end -}}





{{/*
Create a default fully qualified app for postgresql.
*/}}
{{- define "common.postgresql.defaultName" -}}
{{- $prefixName := default "csec" .Values.global.prefixName -}}
{{- $name := default "postgres-postgresql" .Values.global.defaultNameOverride.postgresql -}}
{{- printf "%s-%s" $prefixName $name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Create a default fully qualified app for pgpool.
*/}}
{{- define "common.pgpool.defaultName" -}}
{{- $prefixName := default "csec" .Values.global.prefixName -}}
{{- $name := default "postgres-pgpool" .Values.global.defaultNameOverride.pgpool -}}
{{- printf "%s-%s" $prefixName $name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Create a default fully DSN name for postgresql.
*/}}
{{- define "common.postgresql.DSN" -}}
{{- printf "%s%s%s" "postgres://postgres:password@" (include "common.postgresql.defaultName" .) ":5432/postgres?sslmode=disable" }}
{{- end -}}

{{/*
Create a default fully DSN name for pgpool.
*/}}
{{- define "common.pgpool.DSN" -}}
{{- printf "%s%s%s" "postgres://postgres:password@" (include "common.pgpool.defaultName" .) ":5432/postgres?sslmode=disable" }}
{{- end -}}

