interface Props {
  onChooseRegister: () => void;
  onChooseLogin: () => void;
}

export default function Welcome({ onChooseRegister, onChooseLogin }: Props) {
  return (
    <>
      <p className="muted">Continuous, end-to-end-encrypted folder sync.</p>
      <div className="actions">
        <button className="btn btn-primary" onClick={onChooseRegister}>
          Create an account
        </button>
        <button className="btn btn-secondary" onClick={onChooseLogin}>
          I already have an account
        </button>
      </div>
    </>
  );
}
