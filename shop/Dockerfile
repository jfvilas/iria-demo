FROM maven:3.9-eclipse-temurin-21 AS build
WORKDIR /src
COPY pom.xml ./
RUN mvn -q -B dependency:go-offline
COPY src ./src
RUN mvn -q -B -DskipTests package

FROM eclipse-temurin:21-jre
ARG VERSION=dev
ARG SOURCE
ARG REVISION
LABEL org.opencontainers.image.source=$SOURCE \
      org.opencontainers.image.revision=$REVISION \
      org.opencontainers.image.title="iria-demo shop"
ENV SHOP_VERSION=$VERSION \
    JAVA_TOOL_OPTIONS="-XX:MaxRAMPercentage=75"
RUN useradd --system --uid 10001 shop
USER 10001
COPY --from=build /src/target/shop.jar /app/shop.jar
EXPOSE 8080
ENTRYPOINT ["java", "-jar", "/app/shop.jar"]
