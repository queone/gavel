# <repository name> Architecture

## Purpose

Describe the concrete outcome the system provides and the problem it solves.

## System Summary

Explain what enters the system, what it does, and what it produces before naming implementation components, boundaries, storage, or external integrations.

## Current Platform

- <stack or platform>

## Major Components

- entrypoints and user-facing surfaces
- core domain or business logic
- storage, messaging, or state boundaries
- external integrations and trust boundaries

## Data And Control Flow

Trace the main request, job, or publish path from the user-visible entry point to its result. Explain each practical effect before the component that performs it.

## Architecture Notes

- record stable system decisions here
- prefer durable structure and interfaces over transient implementation detail

## Product Direction

Describe the product direction.

## Conventions

- update this document when architecture or major workflow changes materially
