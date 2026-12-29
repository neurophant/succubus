# SPDX-License-Identifier: MIT
# The catalogue on Spring Boot: built by Maven on the JDK 21 of Temurin, run on the JRE 21 of
# Temurin. The database is the SQLite of Java, in a file.
FROM maven:3.9.16-eclipse-temurin-21 AS build
WORKDIR /app
COPY pom.xml pom.xml
RUN mvn --batch-mode --quiet dependency:go-offline
COPY src src
RUN mvn --batch-mode --quiet package -DskipTests

FROM eclipse-temurin:21.0.13_9-jre-noble
WORKDIR /app
COPY --from=build /app/target/catalogue-1.0.0.jar app.jar
EXPOSE 8080
ENTRYPOINT ["java", "-jar", "app.jar"]
