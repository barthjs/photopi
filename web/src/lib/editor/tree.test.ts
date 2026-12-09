import { describe, expect, it } from 'vitest';

import {
  copyElement,
  elementWithDescendants,
  groupElements,
  locateElement,
  removeElements,
  restackElements,
  ungroupElement,
  walkElements,
} from '@/lib/editor/tree';

type Node = {
  id: string;
  children?: Node[];
};

const childrenOf = (node: Node): Node[] | undefined => node.children;

/** Returns a tree of a, a group g with b and c, and d, in stacking order. */
function tree(): Node[] {
  return [
    {
      id: 'a',
    },
    {
      id: 'g',
      children: [
        {
          id: 'b',
        },
        {
          id: 'c',
        },
      ],
    },
    {
      id: 'd',
    },
  ];
}

/** Returns the IDs of a list without the children of its groups. */
function ids(nodes: Node[]): string[] {
  return nodes.map((node) => node.id);
}

describe('locateElement', () => {
  it('returns the list, position, and groups of an element', () => {
    const nodes = tree();

    const location = locateElement(nodes, 'c', childrenOf);

    expect(location?.element.id).toBe('c');
    expect(location?.siblings).toBe(nodes[1]!.children);
    expect(location?.index).toBe(1);
    expect(ids(location?.ancestors ?? [])).toEqual(['g']);
  });

  it('returns null for an unknown ID', () => {
    expect(locateElement(tree(), 'x', childrenOf)).toBeNull();
  });
});

describe('walkElements', () => {
  it('visits a group before its children with their groups', () => {
    const visited: string[] = [];

    walkElements(tree(), childrenOf, (node, ancestors) =>
      visited.push(`${ids(ancestors).join('/')}:${node.id}`),
    );

    expect(visited).toEqual([':a', ':g', 'g:b', 'g:c', ':d']);
  });
});

describe('elementWithDescendants', () => {
  it('returns a group with its children', () => {
    expect(ids(elementWithDescendants(tree()[1]!, childrenOf))).toEqual(['g', 'b', 'c']);
  });
});

describe('copyElement', () => {
  type Lockable = {
    id: string;
    locked: boolean;
    children?: Lockable[];
  };

  it('gives the copy and the elements of its groups new IDs and unlocks it', () => {
    const group: Lockable = {
      id: 'g',
      locked: true,
      children: [
        {
          id: 'a',
          locked: true,
        },
      ],
    };

    const copy = copyElement(group, (element) => element.children);

    expect(copy.id).not.toBe('g');
    expect(copy.children?.[0]?.id).not.toBe('a');
    expect(copy.locked).toBe(false);
    expect(group.locked).toBe(true);
  });
});

describe('removeElements', () => {
  it('removes the elements also from groups', () => {
    const nodes = tree();

    removeElements(nodes, new Set(['a', 'b']), childrenOf);

    expect(ids(nodes)).toEqual(['g', 'd']);
    expect(ids(nodes[0]!.children!)).toEqual(['c']);
  });

  it('removes a group that no element remains in', () => {
    const nodes = tree();

    removeElements(nodes, new Set(['b', 'c']), childrenOf);

    expect(ids(nodes)).toEqual(['a', 'd']);
  });
});

describe('restackElements', () => {
  it('moves elements one place up and keeps their order', () => {
    const nodes = tree();

    restackElements(nodes, new Set(['a', 'g']), 'forward');

    expect(ids(nodes)).toEqual(['d', 'a', 'g']);
  });

  it('moves elements one place down', () => {
    const nodes = tree();

    restackElements(nodes, new Set(['d']), 'backward');

    expect(ids(nodes)).toEqual(['a', 'd', 'g']);
  });

  it('moves elements to the top and the bottom', () => {
    const nodes = tree();

    restackElements(nodes, new Set(['a']), 'front');
    expect(ids(nodes)).toEqual(['g', 'd', 'a']);

    restackElements(nodes, new Set(['d', 'a']), 'back');
    expect(ids(nodes)).toEqual(['d', 'a', 'g']);
  });

  it('stops an element at the end of the stack', () => {
    const nodes = tree();

    restackElements(nodes, new Set(['d']), 'forward');

    expect(ids(nodes)).toEqual(['a', 'g', 'd']);
  });
});

describe('groupElements', () => {
  it('puts the elements into a group at the place of the topmost one', () => {
    const nodes = tree();

    const group = groupElements(nodes, new Set(['a', 'g']), childrenOf, (children) => ({
      id: 'new',
      children,
    }));

    expect(group?.id).toBe('new');
    expect(ids(nodes)).toEqual(['new', 'd']);
    expect(ids(nodes[0]!.children!)).toEqual(['a', 'g']);
  });

  it('leaves elements of different lists alone', () => {
    const nodes = tree();

    const group = groupElements(nodes, new Set(['a', 'b']), childrenOf, (children) => ({
      id: 'new',
      children,
    }));

    expect(group).toBeNull();
    expect(ids(nodes)).toEqual(['a', 'g', 'd']);
  });
});

describe('ungroupElement', () => {
  it('puts the children at the place of the group', () => {
    const nodes = tree();

    const children = ungroupElement(nodes, 'g', childrenOf);

    expect(ids(children)).toEqual(['b', 'c']);
    expect(ids(nodes)).toEqual(['a', 'b', 'c', 'd']);
  });

  it('changes nothing for an element that is no group', () => {
    const nodes = tree();

    expect(ungroupElement(nodes, 'a', childrenOf)).toEqual([]);
    expect(ids(nodes)).toEqual(['a', 'g', 'd']);
  });
});
