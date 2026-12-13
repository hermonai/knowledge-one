#!/usr/bin/env python3
"""
Hermon Knowledge One MCP Server Package

A Model Context Protocol server that provides access to the Hermon Knowledge One knowledge management API.
"""

__version__ = "1.1.1"
__author__ = "Hermon Knowledge One Team"
__description__ = "Hermon Knowledge One MCP Server - Model Context Protocol server for Hermon Knowledge One API"

from knowledge_one_mcp_server import KnowledgeOneClient, run

__all__ = ["KnowledgeOneClient", "run"]
