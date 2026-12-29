# SPDX-License-Identifier: MIT

"""The settings of the catalogue project: the least Django stands on."""

SECRET_KEY = "the-stand-of-the-catalogue"
DEBUG = False
ALLOWED_HOSTS = ["*"]
ROOT_URLCONF = "project.urls"
INSTALLED_APPS: list[str] = []
MIDDLEWARE: list[str] = []
TEMPLATES: list[dict[str, object]] = []
DATABASES: dict[str, object] = {}
USE_TZ = True
