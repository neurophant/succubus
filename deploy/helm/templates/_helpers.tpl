{{/* SPDX-License-Identifier: MIT */}}

{{/* The name of the objects: the release alone when its name already carries the name of the
chart, the release and the name of the chart otherwise. 63 is the longest label of DNS a name
of an object of Kubernetes takes. */}}
{{- define "succubus.fullname" -}}
{{- if contains "succubus" .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name "succubus" | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{/* The labels every object of the chart carries; the first two select the pods of the release. */}}
{{- define "succubus.labels" -}}
app.kubernetes.io/name: succubus
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}

{{/* The labels that select the pods of the release alone. */}}
{{- define "succubus.selectorLabels" -}}
app.kubernetes.io/name: succubus
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
