{{/* Name and labels, as in helm create. */}}
{{- define "opentodo-read.name" -}}
{{- .Chart.Name | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "opentodo-read.fullname" -}}
{{- if contains .Chart.Name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "opentodo-read.selectorLabels" -}}
app.kubernetes.io/name: {{ include "opentodo-read.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "opentodo-read.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{ include "opentodo-read.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/* The image: the tag defaults to the chart's appVersion, the release it was published with. */}}
{{- define "opentodo-read.image" -}}
{{- printf "%s:%s" .Values.image.repository (.Values.image.tag | default .Chart.AppVersion) }}
{{- end }}

{{/* The Secret holding OTR_SETUP_CODE, or empty when there is none. */}}
{{- define "opentodo-read.setupCodeSecret" -}}
{{- if .Values.setupCode.existingSecret }}
{{- .Values.setupCode.existingSecret }}
{{- else if .Values.setupCode.generate }}
{{- printf "%s-setup-code" (include "opentodo-read.fullname" .) }}
{{- end }}
{{- end }}

{{/* OTR_PUBLIC_URL: the value from env, or https://<ingress.host> for an Ingress with tls. */}}
{{- define "opentodo-read.publicUrl" -}}
{{- $v := index .Values.env "OTR_PUBLIC_URL" | default "" }}
{{- if and (not $v) .Values.ingress.enabled .Values.ingress.tls }}
{{- printf "https://%s" .Values.ingress.host }}
{{- else }}
{{- $v }}
{{- end }}
{{- end }}
