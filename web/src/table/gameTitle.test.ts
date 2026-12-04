import { titleParts } from './gameTitle';

describe('titleParts', () => {
  it('names the villain, then the scenario when its name differs', () => {
    expect(titleParts('Risky Business', 'Norman Osborn')).toEqual([
      'Norman Osborn',
      'Risky Business',
    ]);
    expect(titleParts('Infiltrate the Museum', 'Collector')).toEqual([
      'Collector',
      'Infiltrate the Museum',
    ]);
  });

  it('names the villain alone when the scenario has the same name, whatever the case', () => {
    expect(titleParts('Rhino', 'Rhino')).toEqual(['Rhino']);
    expect(titleParts('Klaw', 'KLAW')).toEqual(['KLAW']);
    expect(titleParts(' Ultron ', 'ultron')).toEqual(['ultron']);
    expect(titleParts('Rhinocéros', 'RHINOCÉROS')).toEqual(['RHINOCÉROS']);
  });

  it('names the scenario alone without a villain', () => {
    expect(titleParts('Wrecking Crew', undefined)).toEqual(['Wrecking Crew']);
  });

  it('names the scenario alone for a blank villain name', () => {
    expect(titleParts('Wrecking Crew', '')).toEqual(['Wrecking Crew']);
    expect(titleParts('Wrecking Crew', '  ')).toEqual(['Wrecking Crew']);
  });
});
