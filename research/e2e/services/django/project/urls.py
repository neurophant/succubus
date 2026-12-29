# SPDX-License-Identifier: MIT

"""The paths of the catalogue: the home page and the search."""

from catalog import views
from django.urls import path

handler404 = views.missing

urlpatterns = [path("", views.home), path("catalog", views.catalog)]
