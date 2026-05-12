#!/usr/bin/env python3
"""
Test script for MathAgent - Topic Detection
"""
import asyncio
from services.math_agent import MathAgent

async def test_agent():
    agent = MathAgent()

    # Test 1: Topic detection - proportion
    print("Test 1 - Proportion topic detection:")
    result = await agent.process_query("Giải bài toán chủ đề proportion là sao ?")
    print(f"Action: {result['action_taken']}")
    print(f"Response: {result['response'][:150]}...")
    print()

    # Test 2: Topic detection - polynomial_ops
    print("Test 2 - Polynomial_ops topic detection:")
    result = await agent.process_query("Tạo bài tập về polynomial_ops")
    print(f"Action: {result['action_taken']}")
    print(f"Response: {result['response'][:150]}...")
    print()

    # Test 3: Topic detection - quadratic_eq
    print("Test 3 - Quadratic equation topic:")
    result = await agent.process_query("Bài tập về quadratic_eq")
    print(f"Action: {result['action_taken']}")
    print(f"Response: {result['response'][:150]}...")
    print()

    # Test 4: No explicit topic
    print("Test 4 - No explicit topic:")
    result = await agent.process_query("Giải bài toán này cho tôi")
    print(f"Action: {result['action_taken']}")
    print(f"Response: {result['response'][:150]}...")

if __name__ == "__main__":
    asyncio.run(test_agent())