# SPDX-License-Identifier: MIT
# The catalogue on ASP.NET Core: published by the SDK 10 of .NET, run on its runtime of ASP.NET
# Core. The database is the SQLite of .NET, in a file.
FROM mcr.microsoft.com/dotnet/sdk:10.0.405 AS build
WORKDIR /app
COPY catalogue.csproj .
RUN dotnet restore catalogue.csproj
COPY . .
RUN dotnet publish catalogue.csproj --configuration Release --output out --no-restore

FROM mcr.microsoft.com/dotnet/aspnet:10.0.16
WORKDIR /app
COPY --from=build /app/out .
ENV ASPNETCORE_URLS=http://0.0.0.0:8080
EXPOSE 8080
ENTRYPOINT ["dotnet", "catalogue.dll"]
